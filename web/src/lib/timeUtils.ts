const jstDate = new Intl.DateTimeFormat('en-CA', {
	timeZone: 'Asia/Tokyo',
	year: 'numeric',
	month: '2-digit',
	day: '2-digit'
});

/** 日本時間の今日を YYYY/MM/DD で返す (API の日付と同じ基準) */
export const today = (now: Date = new Date()): string => jstDate.format(now).replaceAll('-', '/');

/** YYYY/MM/DD を MM/DD にする */
export const formatDate = (dateString: string): string => dateString.slice(5);
