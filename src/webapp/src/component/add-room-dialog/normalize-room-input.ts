export const BOYFRIEND_LIVE_BASE_URL = 'https://zh.boyfriend.show';

const URL_WITH_SCHEME_PATTERN = /^[a-z][a-z\d+.-]*:\/\//i;
const PROFILE_URL = /^(?:https?:\/\/)?zh\.boyfriend\.show\/([a-z0-9_-]{1,128})\/profile\/?(?:[?#].*)?$/i;

export function normalizeRoomInput(value: string, autoCompleteBoyfriend: boolean): string {
    const input = value.trim();
    const shouldComplete = autoCompleteBoyfriend && input && !URL_WITH_SCHEME_PATTERN.test(input) && !PROFILE_URL.test(input);
    const url = shouldComplete ? `${BOYFRIEND_LIVE_BASE_URL}/${input.replace(/^\/+/, '')}` : input;
    return url.replace(PROFILE_URL, `${BOYFRIEND_LIVE_BASE_URL}/$1`);
}
