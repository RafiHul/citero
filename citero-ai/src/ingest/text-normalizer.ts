export function normalizeSopText(raw: string): string {
  const withoutNulls = raw.replace(/\u0000/g, '');
  const unixNewlines = withoutNulls.replace(/\r\n?/g, '\n');

  const cleanedLines = unixNewlines.split('\n').map((line) => {
    const leadingSpacesMatch = /^([ \t]*)/.exec(line);
    const leading = leadingSpacesMatch ? leadingSpacesMatch[1] : '';
    const body = line.slice(leading.length).replace(/[ \t\f\v]+/g, ' ').trimEnd();
    if (!body) {
      return '';
    }
    const preservedIndent = leading.length >= 2 && /^[-*•\d]/.test(body) ? '  ' : '';
    return `${preservedIndent}${body}`;
  });

  return cleanedLines
    .join('\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}

export function countNonWhitespaceChars(text: string): number {
  return text.replace(/\s+/g, '').length;
}

export function assertValidUtf8TextBytes(fileBytes: Uint8Array): string {
  for (let i = 0; i < fileBytes.byteLength; i += 1) {
    if (fileBytes[i] === 0x00) {
      throw new Error('Binary null byte detected in text document.');
    }
  }
  const decoder = new TextDecoder('utf-8', { fatal: true });
  return decoder.decode(fileBytes);
}
