import { IngestValidationError, SupportedFileType, type ExtractedSection } from '../types';
import { parseDocxSections } from './docx-parser';
import { parseMarkdownSections, parsePlainTextSections } from './markdown-text-parser';
import { parsePdfSections, type PdfPagesExtractor } from './pdf-parser';

export interface ParseDocumentOptions {
  pdfExtractor?: PdfPagesExtractor;
}

export async function extractDocumentSections(
  fileBytes: Uint8Array,
  fileType: SupportedFileType,
  options: ParseDocumentOptions = {},
): Promise<ExtractedSection[]> {
  if (fileBytes.byteLength === 0) {
    throw new IngestValidationError('Uploaded document file is empty.');
  }

  switch (fileType) {
    case SupportedFileType.PDF:
      return parsePdfSections(fileBytes, options.pdfExtractor);
    case SupportedFileType.DOCX:
      return parseDocxSections(fileBytes);
    case SupportedFileType.MD:
      return parseMarkdownSections(fileBytes);
    case SupportedFileType.TXT:
      return parsePlainTextSections(fileBytes);
    default:
      throw new IngestValidationError(`Unsupported document file_type: "${String(fileType)}".`);
  }
}
