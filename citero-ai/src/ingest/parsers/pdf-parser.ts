import { extractText } from 'unpdf';
import { countNonWhitespaceChars, normalizeSopText } from '../text-normalizer';
import { IngestValidationError, type ExtractedSection } from '../types';

export const SCANNED_PDF_MIN_CHARS = 50;
export const SCANNED_PDF_SIZE_THRESHOLD_BYTES = 10 * 1024;

export type PdfPagesExtractor = (data: Uint8Array) => Promise<string[]>;

const PDF_MAGIC = [0x25, 0x50, 0x44, 0x46, 0x2d];

function hasPdfMagicHeader(bytes: Uint8Array): boolean {
  if (bytes.byteLength < PDF_MAGIC.length) {
    return false;
  }
  for (let i = 0; i < PDF_MAGIC.length; i += 1) {
    if (bytes[i] !== PDF_MAGIC[i]) {
      return false;
    }
  }
  return true;
}

export async function defaultPdfPagesExtractor(data: Uint8Array): Promise<string[]> {
  const copy = new Uint8Array(data.byteLength);
  copy.set(data);
  const result = await extractText(copy, { mergePages: false });
  return result.text;
}

export async function parsePdfSections(
  fileBytes: Uint8Array,
  extractor: PdfPagesExtractor = defaultPdfPagesExtractor,
): Promise<ExtractedSection[]> {
  if (!hasPdfMagicHeader(fileBytes)) {
    throw new IngestValidationError('Invalid PDF file: missing %PDF- header signature.');
  }

  let rawPages: string[];
  try {
    rawPages = await extractor(fileBytes);
  } catch {
    throw new IngestValidationError(
      'Unable to parse PDF file. The document may be corrupted or password-protected.',
    );
  }

  const sections: ExtractedSection[] = [];
  let totalNonWsChars = 0;

  for (let idx = 0; idx < rawPages.length; idx += 1) {
    const normalized = normalizeSopText(rawPages[idx] ?? '');
    const nonWs = countNonWhitespaceChars(normalized);
    totalNonWsChars += nonWs;

    if (nonWs > 0) {
      sections.push({
        pageNumber: idx + 1,
        sectionTitle: null,
        content: normalized,
      });
    }
  }

  if (
    totalNonWsChars === 0 ||
    (fileBytes.byteLength > SCANNED_PDF_SIZE_THRESHOLD_BYTES &&
      totalNonWsChars < SCANNED_PDF_MIN_CHARS)
  ) {
    throw new IngestValidationError(
      'PDF does not contain a readable text layer (likely a scanned image PDF). Please upload a searchable PDF or text document.',
    );
  }

  return sections;
}
