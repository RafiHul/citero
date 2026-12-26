import type { Citation } from '#lib/types/index.js';

export const MAX_QUESTION_LENGTH = 2000;

export interface StarterPrompt {
	id: string;
	title: string;
	prompt: string;
}

export const STARTER_SOP_PROMPTS: readonly StarterPrompt[] = [
	{
		id: 'refund-policy',
		title: 'Refund & cancellation procedure',
		prompt:
			'What is the official procedure and eligibility criteria for processing a customer refund or cancellation?'
	},
	{
		id: 'incident-escalation',
		title: 'Urgent incident escalation',
		prompt:
			'What steps must staff follow to escalate an urgent operational incident, and who approves it?'
	},
	{
		id: 'verification-checklist',
		title: 'Required verification documents',
		prompt:
			'Which verification documents and checklist items are required before completing a service request?'
	}
];

export interface InlineToken {
	id: string;
	kind: 'text' | 'bold' | 'code';
	value: string;
}

export interface AnswerBlock {
	id: string;
	kind: 'heading' | 'paragraph' | 'ul' | 'ol';
	tokens?: InlineToken[];
	items?: { id: string; tokens: InlineToken[] }[];
}

export interface HighlightSegment {
	id: number;
	text: string;
	highlighted: boolean;
}

export function formatCitationBadgeText(citation: Citation): string {
	const baseTitle = citation.document_title.trim();
	const ver = citation.version.trim();
	const base = ver ? `${baseTitle} ${ver}` : baseTitle;

	if (citation.page_number !== null && citation.page_number > 0) {
		return `${base} • Page ${citation.page_number}`;
	}
	if (citation.section_title && citation.section_title.trim() !== '') {
		return `${base} • ${citation.section_title.trim()}`;
	}
	return base || citation.label;
}

export function formatChunkLocation(
	pageNumber: number | null,
	sectionTitle: string | null
): string {
	const parts: string[] = [];
	if (pageNumber !== null && pageNumber > 0) {
		parts.push(`Page ${pageNumber}`);
	}
	if (sectionTitle && sectionTitle.trim() !== '') {
		parts.push(sectionTitle.trim());
	}
	return parts.length > 0 ? parts.join(' • ') : 'Document Excerpt';
}

export function parseInlineTokens(rawText: string, prefix: string): InlineToken[] {
	const tokens: InlineToken[] = [];
	const pattern = /(\*\*[^*\n]+\*\*|`[^`\n]+`)/g;
	let lastIndex = 0;
	let idx = 0;

	for (const match of rawText.matchAll(pattern)) {
		const matchIndex = match.index ?? 0;
		if (matchIndex > lastIndex) {
			tokens.push({
				id: `${prefix}-t-${idx++}`,
				kind: 'text',
				value: rawText.slice(lastIndex, matchIndex)
			});
		}

		const captured = match[0];
		if (captured.startsWith('**') && captured.endsWith('**')) {
			tokens.push({
				id: `${prefix}-b-${idx++}`,
				kind: 'bold',
				value: captured.slice(2, -2)
			});
		} else if (captured.startsWith('`') && captured.endsWith('`')) {
			tokens.push({
				id: `${prefix}-c-${idx++}`,
				kind: 'code',
				value: captured.slice(1, -1)
			});
		}
		lastIndex = matchIndex + captured.length;
	}

	if (lastIndex < rawText.length) {
		tokens.push({
			id: `${prefix}-t-${idx}`,
			kind: 'text',
			value: rawText.slice(lastIndex)
		});
	}

	if (tokens.length === 0) {
		tokens.push({
			id: `${prefix}-t-0`,
			kind: 'text',
			value: rawText
		});
	}

	return tokens;
}

export function parseAnswerBlocks(content: string): AnswerBlock[] {
	const normalized = content.replace(/\r\n/g, '\n').trim();
	if (!normalized) {
		return [];
	}

	const lines = normalized.split('\n');
	const blocks: AnswerBlock[] = [];
	let blockCounter = 0;
	let i = 0;

	const headingRegex = /^#{1,4}\s+(.+)$/;
	const ulRegex = /^\s*[-*•]\s+(.+)$/;
	const olRegex = /^\s*\d+[.)]\s+(.+)$/;

	while (i < lines.length) {
		const line = lines[i].trim();
		if (!line) {
			i += 1;
			continue;
		}

		const headingMatch = headingRegex.exec(line);
		if (headingMatch) {
			const id = `blk-${blockCounter++}`;
			blocks.push({
				id,
				kind: 'heading',
				tokens: parseInlineTokens(headingMatch[1].trim(), id)
			});
			i += 1;
			continue;
		}

		if (ulRegex.test(lines[i])) {
			const id = `blk-${blockCounter++}`;
			const items: { id: string; tokens: InlineToken[] }[] = [];
			let itemIdx = 0;
			while (i < lines.length) {
				const m = ulRegex.exec(lines[i]);
				if (!m) break;
				const itemId = `${id}-li-${itemIdx++}`;
				items.push({
					id: itemId,
					tokens: parseInlineTokens(m[1].trim(), itemId)
				});
				i += 1;
			}
			blocks.push({ id, kind: 'ul', items });
			continue;
		}

		if (olRegex.test(lines[i])) {
			const id = `blk-${blockCounter++}`;
			const items: { id: string; tokens: InlineToken[] }[] = [];
			let itemIdx = 0;
			while (i < lines.length) {
				const m = olRegex.exec(lines[i]);
				if (!m) break;
				const itemId = `${id}-li-${itemIdx++}`;
				items.push({
					id: itemId,
					tokens: parseInlineTokens(m[1].trim(), itemId)
				});
				i += 1;
			}
			blocks.push({ id, kind: 'ol', items });
			continue;
		}

		const paragraphLines: string[] = [];
		while (i < lines.length) {
			const current = lines[i];
			const trimmed = current.trim();
			if (
				!trimmed ||
				headingRegex.test(trimmed) ||
				ulRegex.test(current) ||
				olRegex.test(current)
			) {
				break;
			}
			paragraphLines.push(trimmed);
			i += 1;
		}

		if (paragraphLines.length > 0) {
			const id = `blk-${blockCounter++}`;
			blocks.push({
				id,
				kind: 'paragraph',
				tokens: parseInlineTokens(paragraphLines.join(' '), id)
			});
		}
	}

	return blocks;
}

function findNormalizedSpan(
	haystack: string,
	rawNeedle: string
): { start: number; end: number } | null {
	let needle = rawNeedle.trim().replace(/^["'“”‘’]+|["'“”‘’]+$/g, '');
	needle = needle.replace(/^\.{3}|^…|\.{3}$|…$/g, '').trim();

	if (needle.length < 6) {
		return null;
	}

	const lowerHaystack = haystack.toLowerCase();
	const lowerNeedle = needle.toLowerCase();
	const directIdx = lowerHaystack.indexOf(lowerNeedle);
	if (directIdx !== -1) {
		return { start: directIdx, end: directIdx + needle.length };
	}

	const normChars: string[] = [];
	const origIndices: number[] = [];
	let prevWasSpace = true;

	for (let idx = 0; idx < haystack.length; idx += 1) {
		const ch = haystack[idx];
		if (/\s/.test(ch)) {
			if (!prevWasSpace) {
				normChars.push(' ');
				origIndices.push(idx);
				prevWasSpace = true;
			}
		} else {
			normChars.push(ch.toLowerCase());
			origIndices.push(idx);
			prevWasSpace = false;
		}
	}

	if (normChars.length > 0 && normChars[normChars.length - 1] === ' ') {
		normChars.pop();
		origIndices.pop();
	}

	const normHaystack = normChars.join('');
	const normNeedle = needle.replace(/\s+/g, ' ').trim().toLowerCase();
	if (normNeedle.length < 6) {
		return null;
	}

	const normMatchIdx = normHaystack.indexOf(normNeedle);
	if (normMatchIdx === -1) {
		return null;
	}

	const startOrig = origIndices[normMatchIdx];
	const lastMatchedNormIdx = normMatchIdx + normNeedle.length - 1;
	const endOrig = (origIndices[lastMatchedNormIdx] ?? startOrig) + 1;

	if (startOrig === undefined || endOrig <= startOrig) {
		return null;
	}
	return { start: startOrig, end: endOrig };
}

export function highlightChunkSegments(content: string, quote: string): HighlightSegment[] {
	if (!content) {
		return [];
	}
	if (!quote || !quote.trim()) {
		return [{ id: 0, text: content, highlighted: false }];
	}

	const span = findNormalizedSpan(content, quote);
	if (!span) {
		return [{ id: 0, text: content, highlighted: false }];
	}

	const segments: HighlightSegment[] = [];
	let nextId = 0;

	if (span.start > 0) {
		segments.push({
			id: nextId++,
			text: content.slice(0, span.start),
			highlighted: false
		});
	}

	segments.push({
		id: nextId++,
		text: content.slice(span.start, span.end),
		highlighted: true
	});

	if (span.end < content.length) {
		segments.push({
			id: nextId,
			text: content.slice(span.end),
			highlighted: false
		});
	}

	return segments;
}
