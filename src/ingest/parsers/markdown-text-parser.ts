import {
  assertValidUtf8TextBytes,
  countNonWhitespaceChars,
  normalizeSopText,
} from '../text-normalizer';
import { IngestValidationError, type ExtractedSection } from '../types';

function decodeUtf8OrThrow(fileBytes: Uint8Array): string {
  try {
    return assertValidUtf8TextBytes(fileBytes);
  } catch {
    throw new IngestValidationError('Text document must be valid UTF-8 without binary data.');
  }
}

export function parseMarkdownString(rawMarkdown: string): ExtractedSection[] {
  const unix = rawMarkdown.replace(/\u0000/g, '').replace(/\r\n?/g, '\n');
  const lines = unix.split('\n');

  const sections: ExtractedSection[] = [];
  let currentHeading: string | null = null;
  let buffer: string[] = [];
  let insideCodeFence = false;

  const flush = () => {
    if (buffer.length === 0) {
      return;
    }
    const content = normalizeSopText(buffer.join('\n'));
    if (countNonWhitespaceChars(content) > 0) {
      sections.push({
        pageNumber: null,
        sectionTitle: currentHeading,
        content,
      });
    }
    buffer = [];
  };

  for (const line of lines) {
    const trimmed = line.trim();
    if (trimmed.startsWith('```') || trimmed.startsWith('~~~')) {
      insideCodeFence = !insideCodeFence;
      buffer.push(line);
      continue;
    }

    if (!insideCodeFence) {
      const headingMatch = /^(#{1,3})\s+(.+?)\s*#*$/.exec(trimmed);
      if (headingMatch) {
        flush();
        currentHeading = headingMatch[2].trim().slice(0, 200);
        continue;
      }
    }

    buffer.push(line);
  }

  flush();
  return sections;
}

export function parseMarkdownSections(fileBytes: Uint8Array): ExtractedSection[] {
  const decoded = decodeUtf8OrThrow(fileBytes);
  const sections = parseMarkdownString(decoded);
  if (sections.length === 0) {
    throw new IngestValidationError('Markdown document contains no readable text content.');
  }
  return sections;
}

export function parsePlainTextSections(fileBytes: Uint8Array): ExtractedSection[] {
  const decoded = decodeUtf8OrThrow(fileBytes);
  const normalized = normalizeSopText(decoded);
  if (countNonWhitespaceChars(normalized) === 0) {
    throw new IngestValidationError('Plain text document contains no readable text content.');
  }
  return [
    {
      pageNumber: null,
      sectionTitle: null,
      content: normalized,
    },
  ];
}
