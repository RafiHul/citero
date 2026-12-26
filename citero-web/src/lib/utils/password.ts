export interface PasswordCheck {
	lengthValid: boolean;
	mixValid: boolean;
	isValid: boolean;
}

export function evaluatePasswordRules(password: string): PasswordCheck {
	const byteLength = new TextEncoder().encode(password).length;
	const charLength = Array.from(password).length;
	const lengthValid = charLength >= 10 && byteLength <= 72;

	const hasLetter = /\p{L}/u.test(password);
	const hasDigitOrSymbol = /[\p{N}\p{P}\p{S}]/u.test(password);
	const mixValid = hasLetter && hasDigitOrSymbol;

	return {
		lengthValid,
		mixValid,
		isValid: lengthValid && mixValid
	};
}
