import { sseManager } from './sse';

test('长时间断线后继续重试，网络恢复时立即重连，取消订阅后不再重试', () => {
  jest.useFakeTimers();
  const original = window.EventSource;
  const source = { addEventListener: jest.fn(), close: jest.fn(), onerror: () => {} };
  const connect = jest.fn(() => source);
  Object.defineProperty(window, 'EventSource', { configurable: true, value: connect });
  const log = jest.spyOn(console, 'error').mockImplementation(() => {});
  const id = sseManager.subscribe('*', 'live_update', jest.fn());
  try {
    for (let i = 0; i < 12; i++) {
      source.onerror();
      jest.advanceTimersByTime(Math.min(1000 * 2 ** i, 30000));
      expect(connect).toHaveBeenCalledTimes(i + 2);
    }
    source.onerror();
    window.dispatchEvent(new Event('online'));
    expect(connect).toHaveBeenCalledTimes(14);
    jest.advanceTimersByTime(30000);
    expect(connect).toHaveBeenCalledTimes(14);
    source.onerror();
    sseManager.unsubscribe(id);
    jest.advanceTimersByTime(30000);
    window.dispatchEvent(new Event('online'));
    expect(connect).toHaveBeenCalledTimes(14);
  } finally {
    sseManager.unsubscribe(id);
    log.mockRestore();
    Object.defineProperty(window, 'EventSource', { configurable: true, value: original });
    jest.useRealTimers();
  }
});
