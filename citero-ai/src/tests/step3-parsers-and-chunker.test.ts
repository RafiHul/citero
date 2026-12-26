import { describe, expect, it } from 'vitest';
import { chunkExtractedSections } from '../ingest/chunker';
import { parseDocxHtmlIntoSections } from '../ingest/parsers/docx-parser';
import { extractDocumentSections } from '../ingest/parsers/index';
import { IngestValidationError, SupportedFileType } from '../ingest/types';

function buildMinimalTwoPagePdf(page1Text: string, page2Text: string): Uint8Array {
  const escapePdfText = (s: string) => s.replace(/\\/g, '\\\\').replace(/\(/g, '\\(').replace(/\)/g, '\\)');
  const stream1 = `BT /F1 12 Tf 72 720 Td (${escapePdfText(page1Text)}) Tj ET`;
  const stream2 = `BT /F1 12 Tf 72 720 Td (${escapePdfText(page2Text)}) Tj ET`;

  const objects = [
    '1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n',
    '2 0 obj\n<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>\nendobj\n',
    '3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R >> >> /Contents 6 0 R >>\nendobj\n',
    '4 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R >> >> /Contents 7 0 R >>\nendobj\n',
    '5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n',
    `6 0 obj\n<< /Length ${Buffer.byteLength(stream1, 'utf8')} >>\nstream\n${stream1}\nendstream\nendobj\n`,
    `7 0 obj\n<< /Length ${Buffer.byteLength(stream2, 'utf8')} >>\nstream\n${stream2}\nendstream\nendobj\n`,
  ];

  let pdf = '%PDF-1.4\n';
  const offsets: number[] = [0];

  for (const obj of objects) {
    offsets.push(Buffer.byteLength(pdf, 'utf8'));
    pdf += obj;
  }

  const xrefStart = Buffer.byteLength(pdf, 'utf8');
  pdf += `xref\n0 ${objects.length + 1}\n`;
  pdf += '0000000000 65535 f \n';
  for (let i = 1; i < offsets.length; i += 1) {
    pdf += `${String(offsets[i]).padStart(10, '0')} 00000 n \n`;
  }
  pdf += `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xrefStart}\n%%EOF\n`;

  return new Uint8Array(Buffer.from(pdf, 'utf8'));
}

function buildMinimalDocxZip(documentXml: string): Uint8Array {
  const files: { name: string; data: Buffer }[] = [
    {
      name: '[Content_Types].xml',
      data: Buffer.from(
        '<?xml version="1.0" encoding="UTF-8"?>' +
          '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">' +
          '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>' +
          '<Default Extension="xml" ContentType="application/xml"/>' +
          '<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>' +
          '</Types>',
        'utf8',
      ),
    },
    {
      name: '_rels/.rels',
      data: Buffer.from(
        '<?xml version="1.0" encoding="UTF-8"?>' +
          '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">' +
          '<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>' +
          '</Relationships>',
        'utf8',
      ),
    },
    {
      name: 'word/document.xml',
      data: Buffer.from(documentXml, 'utf8'),
    },
  ];

  const crcTable = new Uint32Array(256);
  for (let n = 0; n < 256; n += 1) {
    let c = n;
    for (let k = 0; k < 8; k += 1) {
      c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    }
    crcTable[n] = c >>> 0;
  }

  const crc32 = (buf: Buffer): number => {
    let crc = 0xffffffff;
    for (let i = 0; i < buf.length; i += 1) {
      crc = crcTable[(crc ^ buf[i]) & 0xff] ^ (crc >>> 8);
    }
    return (crc ^ 0xffffffff) >>> 0;
  };

  const localParts: Buffer[] = [];
  const centralParts: Buffer[] = [];
  let offset = 0;

  for (const file of files) {
    const nameBuf = Buffer.from(file.name, 'utf8');
    const crc = crc32(file.data);

    const localHeader = Buffer.alloc(30);
    localHeader.writeUInt32LE(0x04034b50, 0);
    localHeader.writeUInt16LE(20, 4);
    localHeader.writeUInt16LE(0, 6);
    localHeader.writeUInt16LE(0, 8);
    localHeader.writeUInt16LE(0, 10);
    localHeader.writeUInt16LE(0, 12);
    localHeader.writeUInt32LE(crc, 14);
    localHeader.writeUInt32LE(file.data.length, 18);
    localHeader.writeUInt32LE(file.data.length, 22);
    localHeader.writeUInt16LE(nameBuf.length, 26);
    localHeader.writeUInt16LE(0, 28);

    localParts.push(localHeader, nameBuf, file.data);

    const centralHeader = Buffer.alloc(46);
    centralHeader.writeUInt32LE(0x02014b50, 0);
    centralHeader.writeUInt16LE(20, 4);
    centralHeader.writeUInt16LE(20, 6);
    centralHeader.writeUInt16LE(0, 8);
    centralHeader.writeUInt16LE(0, 10);
    centralHeader.writeUInt16LE(0, 12);
    centralHeader.writeUInt16LE(0, 14);
    centralHeader.writeUInt32LE(crc, 16);
    centralHeader.writeUInt32LE(file.data.length, 20);
    centralHeader.writeUInt32LE(file.data.length, 24);
    centralHeader.writeUInt16LE(nameBuf.length, 28);
    centralHeader.writeUInt16LE(0, 30);
    centralHeader.writeUInt16LE(0, 32);
    centralHeader.writeUInt16LE(0, 34);
    centralHeader.writeUInt16LE(0, 36);
    centralHeader.writeUInt32LE(0, 38);
    centralHeader.writeUInt32LE(offset, 42);

    centralParts.push(centralHeader, nameBuf);
    offset += localHeader.length + nameBuf.length + file.data.length;
  }

  const centralSize = centralParts.reduce((acc, b) => acc + b.length, 0);
  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0);
  eocd.writeUInt16LE(0, 4);
  eocd.writeUInt16LE(0, 6);
  eocd.writeUInt16LE(files.length, 8);
  eocd.writeUInt16LE(files.length, 10);
  eocd.writeUInt32LE(centralSize, 12);
  eocd.writeUInt32LE(offset, 16);
  eocd.writeUInt16LE(0, 20);

  return new Uint8Array(Buffer.concat([...localParts, ...centralParts, eocd]));
}

describe('Step 3 — Multi-Format Document Parsers & Boundary-Preserving Recursive Chunker', () => {
  it('extracts real multi-page PDFs per page and never merges across page boundaries', async () => {
    const pdfBytes = buildMinimalTwoPagePdf(
      'Page 1 SOP: Cancellations 24 hours prior qualify for a 50 percent refund.',
      'Page 2 SOP: Escalate urgent clinical incidents to the duty supervisor within 15 minutes.',
    );

    const sections = await extractDocumentSections(pdfBytes, SupportedFileType.PDF);
    expect(sections).toHaveLength(2);
    expect(sections[0].pageNumber).toBe(1);
    expect(sections[0].sectionTitle).toBeNull();
    expect(sections[0].content).toContain('50 percent refund');

    expect(sections[1].pageNumber).toBe(2);
    expect(sections[1].content).toContain('15 minutes');

    const chunks = chunkExtractedSections(sections);
    expect(chunks).toHaveLength(2);
    expect(chunks[0].pageNumber).toBe(1);
    expect(chunks[1].pageNumber).toBe(2);
    expect(chunks[0].content).not.toContain('Page 2 SOP');
  });

  it('rejects scanned/image-only PDFs (<50 chars on >10 KB file) and spoofed PDFs with IngestValidationError', async () => {
    const spoofBytes = new TextEncoder().encode('<html>not a pdf</html>');
    await expect(
      extractDocumentSections(spoofBytes, SupportedFileType.PDF),
    ).rejects.toBeInstanceOf(IngestValidationError);

    const largeFakeScanBytes = new Uint8Array(12 * 1024);
    largeFakeScanBytes.set(new TextEncoder().encode('%PDF-1.4\n'));

    await expect(
      extractDocumentSections(largeFakeScanBytes, SupportedFileType.PDF, {
        pdfExtractor: async () => ['   ', 'Page 2'],
      }),
    ).rejects.toThrow(/readable text layer/i);
  });

  it('extracts DOCX headings (H1-H3) as section_title and preserves lists & tables', async () => {
    const htmlSections = parseDocxHtmlIntoSections(`
      <h1>1. Refund Eligibility</h1>
      <p>Requests submitted &gt;= 24 hours prior qualify for a 50% refund.</p>
      <ul><li>Verify payment receipt</li><li>Submit Finance Form RF-02</li></ul>
      <h2>2. Approval Matrix</h2>
      <table><tr><td>Under $500</td><td>Team Lead</td></tr></table>
    `);

    expect(htmlSections).toHaveLength(2);
    expect(htmlSections[0].sectionTitle).toBe('1. Refund Eligibility');
    expect(htmlSections[0].pageNumber).toBeNull();
    expect(htmlSections[0].content).toContain('>= 24 hours');
    expect(htmlSections[0].content).toContain('- Verify payment receipt');
    expect(htmlSections[1].sectionTitle).toBe('2. Approval Matrix');
    expect(htmlSections[1].content).toContain('Under $500 | Team Lead');

    const docxBytes = buildMinimalDocxZip(
      '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>' +
        '<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">' +
        '<w:body>' +
        '<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Emergency Protocol</w:t></w:r></w:p>' +
        '<w:p><w:r><w:t>Notify the on-call incident commander immediately.</w:t></w:r></w:p>' +
        '</w:body></w:document>',
    );

    const parsedDocx = await extractDocumentSections(docxBytes, SupportedFileType.DOCX);
    expect(parsedDocx).toHaveLength(1);
    expect(parsedDocx[0].sectionTitle).toBe('Emergency Protocol');
    expect(parsedDocx[0].content).toContain('incident commander');
  });

  it('splits Markdown by # / ## / ### headings while ignoring headings inside code fences', async () => {
    const md = [
      'Introductory overview paragraph.',
      '',
      '# Access Control Policy',
      'All staff must enable hardware MFA within 24 hours of onboarding.',
      '```bash',
      '# comment inside code block that is NOT a heading',
      'ssh-keygen -t ed25519',
      '```',
      '## Key Rotation Schedule',
      'Rotate service credentials every 90 days.',
    ].join('\n');

    const sections = await extractDocumentSections(
      new TextEncoder().encode(md),
      SupportedFileType.MD,
    );

    expect(sections).toHaveLength(3);
    expect(sections[0].sectionTitle).toBeNull();
    expect(sections[1].sectionTitle).toBe('Access Control Policy');
    expect(sections[1].content).toContain('# comment inside code block');
    expect(sections[2].sectionTitle).toBe('Key Rotation Schedule');
  });

  it('recursively chunks oversized sections with overlap while keeping sequential chunk_index', () => {
    const sentences = Array.from(
      { length: 70 },
      (_, idx) => `Step ${idx + 1}: Verify customer identity and record reference ticket number #${1000 + idx} in the audit log.`,
    );
    const longSectionContent = sentences.join(' ');
    expect(longSectionContent.length).toBeGreaterThan(5500);

    const chunks = chunkExtractedSections(
      [
        {
          pageNumber: 3,
          sectionTitle: null,
          content: longSectionContent,
        },
        {
          pageNumber: 4,
          sectionTitle: null,
          content: 'Short summary on page 4.',
        },
      ],
      { maxChars: 2400, overlapChars: 400 },
    );

    expect(chunks.length).toBeGreaterThanOrEqual(4);
    for (let i = 0; i < chunks.length; i += 1) {
      expect(chunks[i].chunkIndex).toBe(i);
      expect(chunks[i].content.length).toBeLessThanOrEqual(2400);
    }

    const page3Chunks = chunks.filter((c) => c.pageNumber === 3);
    const page4Chunks = chunks.filter((c) => c.pageNumber === 4);
    expect(page3Chunks.length).toBeGreaterThanOrEqual(3);
    expect(page4Chunks).toHaveLength(1);
    expect(page4Chunks[0].content).toBe('Short summary on page 4.');

    const tailSnippet = page3Chunks[0].content.slice(-120);
    expect(page3Chunks[1].content).toContain(tailSnippet);
  });
});
