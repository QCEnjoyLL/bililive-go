import { BOYFRIEND_LIVE_BASE_URL, normalizeRoomInput } from './normalize-room-input';

describe('normalizeRoomInput', () => {
    test.each([
        'https://zh.boyfriend.show/Ab_c-1/profile',
        'https://zh.boyfriend.show/Ab_c-1/profile/?ref=test#about',
        ' HTTP://ZH.BOYFRIEND.SHOW/Ab_c-1/Profile ',
        'zh.boyfriend.show/Ab_c-1/profile',
    ])('资料页不依赖房间号补全开关：%s', (url) => {
        expect(normalizeRoomInput(url, true)).toBe(`${BOYFRIEND_LIVE_BASE_URL}/Ab_c-1`);
        expect(normalizeRoomInput(url, false)).toBe(`${BOYFRIEND_LIVE_BASE_URL}/Ab_c-1`);
    });

    test('支持粘贴资料页相对路径', () => {
        expect(normalizeRoomInput('/abc/profile', true)).toBe(`${BOYFRIEND_LIVE_BASE_URL}/abc`);
    });

    test('默认将纯房间号补全为 BoyFriend 直播间链接', () => {
        expect(normalizeRoomInput('  abc  ', true))
            .toBe(`${BOYFRIEND_LIVE_BASE_URL}/abc`);
    });

    test.each([
        'https://zh.boyfriend.show/whc',
        'https://live.bilibili.com/6',
        'https://live.bilibili.com/6/profile',
        'https://zh.boyfriend.show.example.com/abc/profile',
        'https://zh.boyfriend.show/abc/profile/photos',
        'https://zh.boyfriend.show/profile',
        'HTTP://example.com/room',
    ])('保持完整链接不变：%s', (url) => {
        expect(normalizeRoomInput(url, true)).toBe(url);
    });

    test('关闭自动补全时保持纯房间号不变', () => {
        expect(normalizeRoomInput('abc', false)).toBe('abc');
    });

    test('去除房间号前多余的斜杠', () => {
        expect(normalizeRoomInput('/abc', true))
            .toBe(`${BOYFRIEND_LIVE_BASE_URL}/abc`);
    });

    test('空白输入不会生成无效链接', () => {
        expect(normalizeRoomInput('   ', true)).toBe('');
    });
});
