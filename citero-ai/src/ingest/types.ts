export enum SupportedFileType {
  PDF = 'pdf',
  DOCX = 'docx',
  TXT = 'txt',
  MD = 'md',
}

export class IngestValidationError extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'IngestValidationError';
  }
}

export interface ExtractedSection {
  pageNumber: number | null;
  sectionTitle: string | null;
  content: string;
}

export interface DocumentChunkDraft {
  chunkIndex: number;
  pageNumber: number | null;
  sectionTitle: string | null;
  content: string;
}

export interface IndexedDocumentChunk {
  chunk_index: number;
  page_number: number | null;
  section_title: string | null;
  content: string;
  embedding: number[];
}

export function parseSupportedFileType(raw: string): SupportedFileType | null {
  const normalized = raw.trim().toLowerCase().replace(/^\./, '');
  switch (normalized) {
    case SupportedFileType.PDF:
      return SupportedFileType.PDF;
    case SupportedFileType.DOCX:
      return SupportedFileType.DOCX;
    case SupportedFileType.TXT:
      return SupportedFileType.TXT;
    case SupportedFileType.MD:
      return SupportedFileType.MD;
    default:
      return null;
  }
}
