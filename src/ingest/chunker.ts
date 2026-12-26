import type { DocumentChunkDraft, ExtractedSection } from './types';

export const DEFAULT_TARGET_CHUNK_CHARS = 2400;
export const DEFAULT_CHUNK_OVERLAP_CHARS = 400;
export const DEFAULT_CHUNK_SEPARATORS = ['\n\n', '\n', '. ', ' '] as const;

export interface RecursiveChunkerOptions {
  maxChars?: number;
  overlapChars?: number;
  separators?: readonly string[];
}

function splitWithSeparatorKeepDelimiter(text: string, separator: string): string[] {
  if (separator === '') {
    return Array.from(text);
  }
  const rawParts = text.split(separator);
  if (rawParts.length <= 1) {
    return [text];
  }

  const keepTrailing = separator === '. ';
  const pieces: string[] = [];
  for (let i = 0; i < rawParts.length; i += 1) {
    const part = rawParts[i];
    if (!part) {
      continue;
    }
    if (keepTrailing && i < rawParts.length - 1) {
      pieces.push(`${part}.`);
    } else {
      pieces.push(part);
    }
  }
  return pieces;
}

function hardSplitLongPiece(text: string, maxChars: number, overlapChars: number): string[] {
  const out: string[] = [];
  const step = Math.max(1, maxChars - overlapChars);
  for (let start = 0; start < text.length; start += step) {
    const slice = text.slice(start, start + maxChars).trim();
    if (slice) {
      out.push(slice);
    }
    if (start + maxChars >= text.length) {
      break;
    }
  }
  return out;
}

function joinUnits(units: string[], joiner: string): string {
  return units.join(joiner).trim();
}

function joinerForSeparator(separator: string): string {
  if (separator === '\n\n') return '\n\n';
  if (separator === '\n') return '\n';
  return ' ';
}

function splitTextRecursively(
  text: string,
  maxChars: number,
  overlapChars: number,
  separators: readonly string[],
): string[] {
  const trimmed = text.trim();
  if (!trimmed) {
    return [];
  }
  if (trimmed.length <= maxChars) {
    return [trimmed];
  }

  if (separators.length === 0) {
    return hardSplitLongPiece(trimmed, maxChars, overlapChars);
  }

  const [currentSep, ...restSeps] = separators;
  const parts = splitWithSeparatorKeepDelimiter(trimmed, currentSep);

  if (parts.length <= 1) {
    return splitTextRecursively(trimmed, maxChars, overlapChars, restSeps);
  }

  const joiner = joinerForSeparator(currentSep);
  const atomicPieces: string[] = [];

  for (const part of parts) {
    const cleanPart = part.trim();
    if (!cleanPart) {
      continue;
    }
    if (cleanPart.length <= maxChars) {
      atomicPieces.push(cleanPart);
    } else {
      atomicPieces.push(...splitTextRecursively(cleanPart, maxChars, overlapChars, restSeps));
    }
  }

  const chunks: string[] = [];
  let windowUnits: string[] = [];
  let windowLen = 0;

  const flushWindow = () => {
    if (windowUnits.length === 0) {
      return;
    }
    const merged = joinUnits(windowUnits, joiner);
    if (merged) {
      chunks.push(merged);
    }
  };

  for (const unit of atomicPieces) {
    const addedLen = windowUnits.length === 0 ? unit.length : joiner.length + unit.length;

    if (windowLen + addedLen > maxChars && windowUnits.length > 0) {
      flushWindow();

      if (overlapChars > 0) {
        const retained: string[] = [];
        let retainedLen = 0;
        for (let idx = windowUnits.length - 1; idx >= 0; idx -= 1) {
          const candidate = windowUnits[idx];
          const extra = retained.length === 0 ? candidate.length : joiner.length + candidate.length;
          if (retainedLen + extra > overlapChars && retained.length > 0) {
            break;
          }
          if (candidate.length >= maxChars) {
            break;
          }
          retained.unshift(candidate);
          retainedLen += extra;
          if (retainedLen >= overlapChars) {
            break;
          }
        }

        while (
          retained.length > 0 &&
          joinUnits(retained, joiner).length + joiner.length + unit.length > maxChars
        ) {
          retained.shift();
        }

        windowUnits = retained;
        windowLen = windowUnits.length > 0 ? joinUnits(windowUnits, joiner).length : 0;
      } else {
        windowUnits = [];
        windowLen = 0;
      }
    }

    windowUnits.push(unit);
    windowLen = joinUnits(windowUnits, joiner).length;
  }

  flushWindow();
  return chunks;
}

export function chunkExtractedSections(
  sections: ExtractedSection[],
  options: RecursiveChunkerOptions = {},
): DocumentChunkDraft[] {
  const maxChars = Math.max(100, options.maxChars ?? DEFAULT_TARGET_CHUNK_CHARS);
  const overlapChars = Math.max(
    0,
    Math.min(options.overlapChars ?? DEFAULT_CHUNK_OVERLAP_CHARS, Math.floor(maxChars / 2)),
  );
  const separators = options.separators ?? DEFAULT_CHUNK_SEPARATORS;

  const drafts: DocumentChunkDraft[] = [];
  let nextChunkIndex = 0;

  for (const section of sections) {
    const pieces = splitTextRecursively(section.content, maxChars, overlapChars, separators);
    for (const content of pieces) {
      drafts.push({
        chunkIndex: nextChunkIndex,
        pageNumber: section.pageNumber,
        sectionTitle: section.sectionTitle,
        content,
      });
      nextChunkIndex += 1;
    }
  }

  return drafts;
}
