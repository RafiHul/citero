import mammoth from 'mammoth';
import { countNonWhitespaceChars, normalizeSopText } from '../text-normalizer';
import { IngestValidationError, type ExtractedSection } from '../types';

const ZIP_MAGIC = [0x50, 0x4b, 0x03, 0x04];

function hasZipMagicHeader(bytes: Uint8Array): boolean {
  if (bytes.byteLength < ZIP_MAGIC.length) {
    return false;
  }
  for (let i = 0; i < ZIP_MAGIC.length; i += 1) {
    if (bytes[i] !== ZIP_MAGIC[i]) {
      return false;
    }
  }
  return true;
}

function decodeHtmlEntities(input: string): string {
  return input
    .replace(/&nbsp;/gi, ' ')
    .replace(/&amp;/gi, '&')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#39;|&apos;/gi, "'")
    .replace(/&#x([0-9a-f]+);/gi, (_, hex: string) => {
      const code = Number.parseInt(hex, 16);
      return Number.isFinite(code) ? String.fromCodePoint(code) : '';
    })
    .replace(/&#(\d+);/g, (_, dec: string) => {
      const code = Number.parseInt(dec, 10);
      return Number.isFinite(code) ? String.fromCodePoint(code) : '';
    });
}

function stripInlineTags(htmlFragment: string): string {
  const withLineBreaks = htmlFragment
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/t[dh]>\s*<t[dh][^>]*>/gi, ' | ');
  const stripped = withLineBreaks.replace(/<[^>]+>/g, '');
  return decodeHtmlEntities(stripped);
}

export function parseDocxHtmlIntoSections(html: string): ExtractedSection[] {
  const blockRegex = /<(h[1-6]|p|li|tr)\b[^>]*>([\s\S]*?)<\/\1>/gi;
  const sections: ExtractedSection[] = [];

  let currentHeading: string | null = null;
  let currentParagraphs: string[] = [];

  const flushCurrent = () => {
    if (currentParagraphs.length === 0) {
      return;
    }
    const combined = normalizeSopText(currentParagraphs.join('\n\n'));
    if (countNonWhitespaceChars(combined) > 0) {
      sections.push({
        pageNumber: null,
        sectionTitle: currentHeading,
        content: combined,
      });
    }
    currentParagraphs = [];
  };

  let matchedAnyBlock = false;
  for (const match of html.matchAll(blockRegex)) {
    matchedAnyBlock = true;
    const tag = match[1].toLowerCase();
    const innerHtml = match[2];
    const cleanText = normalizeSopText(stripInlineTags(innerHtml));

    if (!cleanText) {
      continue;
    }

    if (tag === 'h1' || tag === 'h2' || tag === 'h3') {
      flushCurrent();
      currentHeading = cleanText.replace(/\s+/g, ' ').slice(0, 200);
      continue;
    }

    if (tag === 'li') {
      currentParagraphs.push(`- ${cleanText}`);
    } else {
      currentParagraphs.push(cleanText);
    }
  }

  flushCurrent();

  if (!matchedAnyBlock) {
    const fallback = normalizeSopText(stripInlineTags(html));
    if (countNonWhitespaceChars(fallback) > 0) {
      sections.push({
        pageNumber: null,
        sectionTitle: null,
        content: fallback,
      });
    }
  }

  return sections;
}

export async function parseDocxSections(fileBytes: Uint8Array): Promise<ExtractedSection[]> {
  if (!hasZipMagicHeader(fileBytes)) {
    throw new IngestValidationError('Invalid DOCX file: missing OOXML archive header.');
  }

  let html: string;
  try {
    const result = await mammoth.convertToHtml(
      { buffer: Buffer.from(fileBytes) },
      {
        convertImage: mammoth.images.imgElement(async () => ({ src: '' })),
      },
    );
    html = result.value;
  } catch {
    throw new IngestValidationError(
      'Unable to parse DOCX file. The document may be corrupted or unsupported.',
    );
  }

  const sections = parseDocxHtmlIntoSections(html);
  if (sections.length === 0) {
    throw new IngestValidationError('DOCX document contains no readable text content.');
  }

  return sections;
}
