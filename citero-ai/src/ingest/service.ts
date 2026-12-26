import { chunkExtractedSections, type RecursiveChunkerOptions } from './chunker';
import { extractDocumentSections, type ParseDocumentOptions } from './parsers/index';
import {
  IngestValidationError,
  type IndexedDocumentChunk,
  type SupportedFileType,
} from './types';

export interface BatchEmbedder {
  embedBatch(texts: string[], signal?: AbortSignal): Promise<number[][]>;
}

export interface DocumentIngestionServiceOptions {
  embedder: BatchEmbedder;
  chunkerOptions?: RecursiveChunkerOptions;
  parseOptions?: ParseDocumentOptions;
}

export interface IngestDocumentInput {
  fileBytes: Uint8Array;
  fileType: SupportedFileType;
  signal?: AbortSignal;
}

export class DocumentIngestionService {
  private readonly embedder: BatchEmbedder;
  private readonly chunkerOptions?: RecursiveChunkerOptions;
  private readonly parseOptions?: ParseDocumentOptions;

  constructor(options: DocumentIngestionServiceOptions) {
    this.embedder = options.embedder;
    this.chunkerOptions = options.chunkerOptions;
    this.parseOptions = options.parseOptions;
  }

  async ingestDocument(input: IngestDocumentInput): Promise<IndexedDocumentChunk[]> {
    const sections = await extractDocumentSections(
      input.fileBytes,
      input.fileType,
      this.parseOptions,
    );

    const drafts = chunkExtractedSections(sections, this.chunkerOptions);
    if (drafts.length === 0) {
      throw new IngestValidationError('Document did not produce any indexable text chunks.');
    }

    const vectors = await this.embedder.embedBatch(
      drafts.map((draft) => draft.content),
      input.signal,
    );

    if (vectors.length !== drafts.length) {
      throw new Error(
        `Embedding count mismatch: received ${vectors.length} vectors for ${drafts.length} chunks.`,
      );
    }

    return drafts.map((draft, idx) => ({
      chunk_index: draft.chunkIndex,
      page_number: draft.pageNumber,
      section_title: draft.sectionTitle,
      content: draft.content,
      embedding: vectors[idx],
    }));
  }
}
