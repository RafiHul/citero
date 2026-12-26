const rtf = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });
const shortDateFormatter = new Intl.DateTimeFormat('en-US', {
	month: 'short',
	day: 'numeric'
});
const fullDateFormatter = new Intl.DateTimeFormat('en-US', {
	month: 'short',
	day: 'numeric',
	year: 'numeric'
});

export function formatSessionTimestamp(isoString: string): string {
	const parsed = Date.parse(isoString);
	if (Number.isNaN(parsed)) {
		return '';
	}

	const now = Date.now();
	const diffSeconds = Math.round((parsed - now) / 1000);
	const absSeconds = Math.abs(diffSeconds);

	if (absSeconds < 45) {
		return 'Just now';
	}

	const diffMinutes = Math.round(diffSeconds / 60);
	if (Math.abs(diffMinutes) < 60) {
		return rtf.format(diffMinutes, 'minute');
	}

	const diffHours = Math.round(diffSeconds / 3600);
	if (Math.abs(diffHours) < 24) {
		return rtf.format(diffHours, 'hour');
	}

	const diffDays = Math.round(diffSeconds / 86400);
	if (Math.abs(diffDays) < 7) {
		return rtf.format(diffDays, 'day');
	}

	const date = new Date(parsed);
	const currentYear = new Date(now).getFullYear();
	if (date.getFullYear() === currentYear) {
		return shortDateFormatter.format(date);
	}

	return fullDateFormatter.format(date);
}
