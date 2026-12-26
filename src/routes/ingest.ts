import { registerApiRoute } from '@mastra/core/server';
import type { Context, MiddlewareHandler } from 'hono';
import { bodyLimit } from 'hono/body-limit';
import { InternalErrorCode, jsonError } from '../http/errors';
import { DocumentIngestionService } from '../ingest/service';
import {
  IngestValidationError,
  parseSupportedFileType,
  type SupportedFileType,
} from '../ingest/types';
import { UpstreamAiError } from '../services/embedding';

const MULTIPART_OVERHEAD_BYTES = 1024 * 1024;

function inferExtensionFromFileName(fileName: string): string {
  const trimmed = fileName.trim();
  const dotIdx = trimmed.lastIndexOf('.');
  if (dotIdx <= 0 || dotIdx === trimmed.length - 1) {
    return '';
  }
  return trimmed.slice(dotIdx + 1);
}

function resolveFileType(explicitField: unknown, file: File): SupportedFileType | null {
  if (typeof explicitField === 'string' && explicitField.trim() !== '') {
    return parseSupportedFileType(explicitField);
  }
  const inferred = inferExtensionFromFileName(file.name);
  return inferred ? parseSupportedFileType(inferred) : null;
}

export async function handleIngestRequest(
  c: Context,
  service: DocumentIngestionService,
  maxUploadBytes: number,
): Promise<Response> {
  const contentType = (c.req.header('Content-Type') ?? '').toLowerCase();
  if (!contentType.includes('multipart/form-data')) {
    return jsonError(
      c,
      400,
      InternalErrorCode.BAD_REQUEST,
      'Content-Type must be multipart/form-data.',
    );
  }

  const rawContentLength = c.req.header('Content-Length');
  if (rawContentLength) {
    const declaredBytes = Number(rawContentLength);
    if (Number.isFinite(declaredBytes) && declaredBytes > maxUploadBytes + MULTIPART_OVERHEAD_BYTES) {
      return jsonError(
        c,
        413,
        InternalErrorCode.PAYLOAD_TOO_LARGE,
        `Uploaded file exceeds the ${Math.floor(maxUploadBytes / (1024 * 1024))} MB maximum size limit.`,
      );
    }
  }

  let formData: FormData;
  try {
    formData = await c.req.formData();
  } catch {
    return jsonError(c, 400, InternalErrorCode.BAD_REQUEST, 'Invalid multipart/form-data payload.');
  }

  const fileEntry = formData.get('file');
  if (!(fileEntry instanceof File)) {
    return jsonError(
      c,
      422,
      InternalErrorCode.VALIDATION_ERROR,
      "Multipart field 'file' is required.",
      { file: 'Document file is required' },
    );
  }

  if (fileEntry.size === 0) {
    return jsonError(
      c,
      422,
      InternalErrorCode.UNPROCESSABLE_DOCUMENT,
      'Uploaded document file is empty.',
    );
  }

  if (fileEntry.size > maxUploadBytes) {
    return jsonError(
      c,
      413,
      InternalErrorCode.PAYLOAD_TOO_LARGE,
      `Uploaded file exceeds the ${Math.floor(maxUploadBytes / (1024 * 1024))} MB maximum size limit.`,
    );
  }

  const rawFileType = formData.get('file_type');
  const fileType = resolveFileType(rawFileType, fileEntry);
  if (!fileType) {
    return jsonError(
      c,
      422,
      InternalErrorCode.VALIDATION_ERROR,
      'Unsupported file_type. Expected one of: pdf, docx, txt, md.',
      { file_type: 'Must be pdf, docx, txt, or md' },
    );
  }

  try {
    const arrayBuffer = await fileEntry.arrayBuffer();
    const chunks = await service.ingestDocument({
      fileBytes: new Uint8Array(arrayBuffer),
      fileType,
      signal: c.req.raw.signal,
    });
    return c.json({ chunks }, 200);
  } catch (err) {
    if (err instanceof IngestValidationError) {
      return jsonError(c, 422, InternalErrorCode.UNPROCESSABLE_DOCUMENT, err.message);
    }
    if (err instanceof UpstreamAiError) {
      return jsonError(c, 502, InternalErrorCode.UPSTREAM_AI_ERROR, err.message);
    }
    return jsonError(
      c,
      500,
      InternalErrorCode.INTERNAL_ERROR,
      'Unexpected error while ingesting document.',
    );
  }
}

export function createInternalIngestRoute(
  internalAuth: MiddlewareHandler,
  getService: () => DocumentIngestionService,
  getMaxUploadBytes: () => number,
) {
  const streamBodyGuard: MiddlewareHandler = async (c, next) => {
    const maxBytes = getMaxUploadBytes() + MULTIPART_OVERHEAD_BYTES;
    const limiter = bodyLimit({
      maxSize: maxBytes,
      onError: (ctx) =>
        jsonError(
          ctx,
          413,
          InternalErrorCode.PAYLOAD_TOO_LARGE,
          `Uploaded request exceeds the ${Math.floor(getMaxUploadBytes() / (1024 * 1024))} MB maximum size limit.`,
        ),
    });
    return limiter(c, next);
  };

  return registerApiRoute('/internal/ingest', {
    method: 'POST',
    middleware: [internalAuth, streamBodyGuard],
    handler: async (c) => handleIngestRequest(c, getService(), getMaxUploadBytes()),
  });
}
