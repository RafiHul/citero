import { Hono } from 'hono';
import { describe, expect, it } from 'vitest';
import { FIXED_EMBEDDING_DIMENSIONS } from '../config/env';
import { InternalErrorCode } from '../http/errors';
import { DocumentIngestionService } from '../ingest/service';
import type { IndexedDocumentChunk } from '../ingest/types';
import { handleIngestRequest } from '../routes/ingest';
import {
  createInternalAuthMiddleware,
  INTERNAL_API_KEY_HEADER,
} from '../security/internal-auth';

function buildMinimalOnePagePdf(pageText: string): Uint8Array<ArrayBuffer> {
  const escaped = pageText.replace(/\\/g, '\\\\').replace(/\(/g, '\\(').replace(/\)/g, '\\)');
  const stream = `BT /F1 12 Tf 72 720 Td (${escaped}) Tj ET`;

  const objects = [
    '1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n',
    '2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n',
    '3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>\nendobj\n',
    '4 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n',
    `5 0 obj\n<< /Length ${Buffer.byteLength(stream, 'utf8')} >>\nstream\n${stream}\nendstream\nendobj\n`,
  ];

  let pdf = '%PDF-1.4\n';
  const offsets: number[] = [0];
  for (const obj of objects) {
    offsets.push(Buffer.byteLength(pdf, 'utf8'));
    pdf += obj;
  }

  const xrefStart = Buffer.byteLength(pdf, 'utf8');
  pdf += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`;
  for (let i = 1; i < offsets.length; i += 1) {
    pdf += `${String(offsets[i]).padStart(10, '0')} 00000 n \n`;
  }
  pdf += `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xrefStart}\n%%EOF\n`;
  return new TextEncoder().encode(pdf);
}

describe('Step 4 — Document Ingestion Pipeline & POST /internal/ingest', () => {
  const secret = 'citero-internal-ingest-secret';
  const maxBytes = 1024 * 1024;

  const fakeEmbedder = {
    embedBatch: async (texts: string[]) =>
      texts.map((_, idx) => {
        const vec = new Array<number>(FIXED_EMBEDDING_DIMENSIONS).fill(0);
        vec[0] = idx + 1;
        return vec;
      }),
  };

  function createTestApp() {
    const service = new DocumentIngestionService({ embedder: fakeEmbedder });
    const app = new Hono();
    app.use('/internal/*', createInternalAuthMiddleware(() => secret));
    app.post('/internal/ingest', (c) => handleIngestRequest(c, service, maxBytes));
    return app;
  }

  it('ingests PDF and Markdown uploads and returns exact 1536-dim chunks contract', async () => {
    const app = createTestApp();

    const pdfBytes = buildMinimalOnePagePdf(
      'Refund SOP v2.0: Customers cancelling 24 hours ahead receive a 50% refund.',
    );
    const pdfForm = new FormData();
    pdfForm.set('file', new File([pdfBytes], 'refund_sop.pdf', { type: 'application/pdf' }));
    pdfForm.set('file_type', 'pdf');

    const pdfRes = await app.request('/internal/ingest', {
      method: 'POST',
      headers: { [INTERNAL_API_KEY_HEADER]: secret },
      body: pdfForm,
    });
    expect(pdfRes.status).toBe(200);
    const pdfJson = (await pdfRes.json()) as { chunks: IndexedDocumentChunk[] };
    expect(pdfJson.chunks).toHaveLength(1);
    expect(pdfJson.chunks[0].chunk_index).toBe(0);
    expect(pdfJson.chunks[0].page_number).toBe(1);
    expect(pdfJson.chunks[0].section_title).toBeNull();
    expect(pdfJson.chunks[0].content).toContain('50% refund');
    expect(pdfJson.chunks[0].embedding).toHaveLength(1536);

    const mdContent = [
      '# Onboarding Procedure',
      '1. Issue corporate email account.',
      '',
      '## Equipment Handover',
      '2. Register laptop serial number in IT inventory.',
    ].join('\n');
    const mdForm = new FormData();
    mdForm.set('file', new File([mdContent], 'onboarding.md', { type: 'text/markdown' }));
    mdForm.set('file_type', 'md');

    const mdRes = await app.request('/internal/ingest', {
      method: 'POST',
      headers: { [INTERNAL_API_KEY_HEADER]: secret },
      body: mdForm,
    });
    expect(mdRes.status).toBe(200);
    const mdJson = (await mdRes.json()) as { chunks: IndexedDocumentChunk[] };
    expect(mdJson.chunks).toHaveLength(2);
    expect(mdJson.chunks[0].chunk_index).toBe(0);
    expect(mdJson.chunks[0].section_title).toBe('Onboarding Procedure');
    expect(mdJson.chunks[0].page_number).toBeNull();
    expect(mdJson.chunks[1].chunk_index).toBe(1);
    expect(mdJson.chunks[1].section_title).toBe('Equipment Handover');
    expect(mdJson.chunks[1].embedding[0]).toBe(2);
  });

  it('returns 422 UNPROCESSABLE_DOCUMENT on scanned/empty PDFs so citero-api marks indexing_status=failed', async () => {
    const app = createTestApp();

    const emptyPdfBytes = buildMinimalOnePagePdf('');
    const scanForm = new FormData();
    scanForm.set('file', new File([emptyPdfBytes], 'scanned.pdf', { type: 'application/pdf' }));
    scanForm.set('file_type', 'pdf');

    const res = await app.request('/internal/ingest', {
      method: 'POST',
      headers: { [INTERNAL_API_KEY_HEADER]: secret },
      body: scanForm,
    });
    expect(res.status).toBe(422);
    const body = (await res.json()) as {
      error: { code: InternalErrorCode; message: string };
    };
    expect(body.error.code).toBe(InternalErrorCode.UNPROCESSABLE_DOCUMENT);
    expect(body.error.message).toMatch(/readable text layer/i);
  });

  it('enforces auth (401), file_type validation (422), and upload size ceiling (413)', async () => {
    const app = createTestApp();

    const form1 = new FormData();
    form1.set('file', new File(['hello'], 'notes.txt', { type: 'text/plain' }));
    form1.set('file_type', 'txt');

    const unauth = await app.request('/internal/ingest', {
      method: 'POST',
      body: form1,
    });
    expect(unauth.status).toBe(401);

    const badTypeForm = new FormData();
    badTypeForm.set('file', new File(['binary'], 'script.exe'));
    badTypeForm.set('file_type', 'exe');
    const badTypeRes = await app.request('/internal/ingest', {
      method: 'POST',
      headers: { [INTERNAL_API_KEY_HEADER]: secret },
      body: badTypeForm,
    });
    expect(badTypeRes.status).toBe(422);
    const badTypeJson = (await badTypeRes.json()) as { error: { code: InternalErrorCode } };
    expect(badTypeJson.error.code).toBe(InternalErrorCode.VALIDATION_ERROR);

    const oversizedBytes = new Uint8Array(maxBytes + 1024);
    oversizedBytes.fill(65);
    const bigForm = new FormData();
    bigForm.set('file', new File([oversizedBytes], 'huge.txt', { type: 'text/plain' }));
    bigForm.set('file_type', 'txt');

    const bigRes = await app.request('/internal/ingest', {
      method: 'POST',
      headers: { [INTERNAL_API_KEY_HEADER]: secret },
      body: bigForm,
    });
    expect(bigRes.status).toBe(413);
    const bigJson = (await bigRes.json()) as { error: { code: InternalErrorCode } };
    expect(bigJson.error.code).toBe(InternalErrorCode.PAYLOAD_TOO_LARGE);
  });
});
