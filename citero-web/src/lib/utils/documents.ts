import type { BadgeVariant } from '#lib/components/ui/Badge.svelte';
import type { AccessLevel, AllowedFileType } from '#lib/types/index.js';

export const MAX_UPLOAD_MEGABYTES = 20;
export const MAX_UPLOAD_BYTES = MAX_UPLOAD_MEGABYTES * 1024 * 1024;
export const ALLOWED_EXTENSIONS: readonly AllowedFileType[] = ['pdf', 'docx', 'txt', 'md'];

export function extractFileExtension(fileName: string): string {
	const clean = fileName.trim();
	const dotIndex = clean.lastIndexOf('.');
	if (dotIndex <= 0 || dotIndex === clean.length - 1) {
		return '';
	}
	return clean.slice(dotIndex + 1).toLowerCase();
}

export function isAllowedExtension(ext: string): ext is AllowedFileType {
	return (ALLOWED_EXTENSIONS as readonly string[]).includes(ext);
}

export function validateSopFile(file: File | null): string | null {
	if (!file) {
		return 'Select an SOP document file (.pdf, .docx, .txt, or .md).';
	}
	const ext = extractFileExtension(file.name);
	if (!isAllowedExtension(ext)) {
		return 'Unsupported file format. Only .pdf, .docx, .txt, and .md files are accepted.';
	}
	if (file.size === 0) {
		return 'The selected file is empty.';
	}
	if (file.size > MAX_UPLOAD_BYTES) {
		return `File size exceeds the ${MAX_UPLOAD_MEGABYTES} MB maximum limit.`;
	}
	return null;
}

export function formatFileSize(bytes: number): string {
	if (!Number.isFinite(bytes) || bytes <= 0) {
		return '0 B';
	}
	if (bytes < 1024) {
		return `${bytes} B`;
	}
	const kb = bytes / 1024;
	if (kb < 1024) {
		return `${kb.toFixed(1)} KB`;
	}
	const mb = kb / 1024;
	return `${mb.toFixed(2)} MB`;
}

export function suggestTitleFromFileName(fileName: string): string {
	const base = fileName.replace(/\.[^.]+$/, '').trim();
	if (!base) {
		return '';
	}
	const normalized = base.replace(/[_-]+/g, ' ').replace(/\s+/g, ' ').trim();
	return normalized.replace(/\b[a-z]/g, (ch) => ch.toUpperCase()).slice(0, 255);
}

export function formatAccessLevelLabel(level: AccessLevel): string {
	switch (level) {
		case 'all_staff':
			return 'All Staff';
		case 'division_only':
			return 'Division Only';
		case 'manager_only':
			return 'Admin Only';
	}
}

export function accessLevelBadgeVariant(level: AccessLevel): BadgeVariant {
	switch (level) {
		case 'all_staff':
			return 'brand';
		case 'division_only':
			return 'neutral';
		case 'manager_only':
			return 'warning';
	}
}
