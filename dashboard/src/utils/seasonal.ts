export const isChristmasSeason = (date = new Date()) =>
	date.getMonth() === 11 || (date.getMonth() === 0 && date.getDate() < 7);
