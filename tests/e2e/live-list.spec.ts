import { test, expect } from '@playwright/test';

/**
 * 监控列表页面测试
 * 
 * 测试主页的直播间列表功能
 */
test.describe('监控列表页面测试', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
    await page.waitForLoadState('domcontentloaded');
  });

  test('页面标题和头部正确显示', async ({ page }) => {
    // 验证 logo 文本
    await expect(page.getByText('Bililive-go')).toBeVisible();

    // 验证页面布局
    await expect(page.getByRole('banner')).toBeVisible();
    await expect(page.getByRole('banner')).toBeVisible();
  });

  test('直播间列表表格存在', async ({ page }) => {
    // 验证表格存在
    const table = page.locator('.ant-table');
    await expect(table).toBeVisible();

    // 验证表格头
    const tableHeader = page.locator('.ant-table-thead');
    await expect(tableHeader).toBeVisible();
  });

  test('表格包含必要的列', async ({ page }) => {
    // 等待表格加载
    await page.waitForSelector('.ant-table-thead');

    // 验证列标题（可能在大屏幕或小屏幕模式下不同）
    const headerCells = page.locator('.ant-table-thead th');
    const headerCount = await headerCells.count();
    expect(headerCount).toBeGreaterThanOrEqual(3);
  });

  test('Tabs 标签页切换', async ({ page }) => {
    // 如果有标签页，测试切换
    const tabs = page.locator('.ant-tabs');

    if (await tabs.isVisible()) {
      const tabItems = page.locator('.ant-tabs-tab');
      const tabCount = await tabItems.count();

      if (tabCount > 1) {
        // 点击第二个标签
        await tabItems.nth(1).click();
        await page.waitForTimeout(300);

        // 验证标签激活状态改变
        await expect(tabItems.nth(1)).toHaveClass(/ant-tabs-tab-active/);
      }
    }
  });

  test('添加直播间按钮存在', async ({ page }) => {
    // 查找添加按钮（可能在不同位置）
    const addButton = page.locator('button').filter({ hasText: /添加|新增|Add/i });

    // 如果找到添加按钮，验证其可见性
    if (await addButton.first().isVisible()) {
      await expect(addButton.first()).toBeEnabled();
    }
  });

  test('表格支持排序', async ({ page }) => {
    // 等待表格加载
    await page.waitForSelector('.ant-table-thead');

    // 找到可排序的列标题
    const sortableHeader = page.locator('.ant-table-column-sorters').first();

    if (await sortableHeader.isVisible()) {
      // 点击排序
      await sortableHeader.click();
      await page.waitForTimeout(300);

      // 验证排序图标出现
      const sorterIcon = page.locator('.ant-table-column-sorter-up, .ant-table-column-sorter-down');
      await expect(sorterIcon.first()).toBeVisible();
    }
  });
});

test.describe('添加直播间对话框测试', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
    await page.waitForLoadState('domcontentloaded');
  });

  test('点击添加按钮显示对话框', async ({ page }) => {
    // 查找添加按钮
    const addButton = page.locator('button').filter({ hasText: /添加|新增/i }).first();

    if (await addButton.isVisible()) {
      await addButton.click();

      // 等待对话框出现
      await page.waitForTimeout(500);

      // 验证对话框存在
      const modal = page.locator('.ant-modal');
      await expect(modal).toBeVisible();

      // 验证对话框标题
      await expect(page.getByText('添加直播间')).toBeVisible();

      // 验证输入框存在
      const input = modal.locator('input');
      await expect(input).toBeVisible();

      // 关闭对话框
      await page.locator('.ant-modal-close').click();
      await page.waitForTimeout(300);
    }
  });

  test('对话框取消按钮可以关闭', async ({ page }) => {
    const addButton = page.locator('button').filter({ hasText: /添加|新增/i }).first();

    if (await addButton.isVisible()) {
      await addButton.click();
      await page.waitForTimeout(500);

      // 点击取消按钮
      await page.getByRole('button', { name: /取消|Cancel/i }).click();
      await page.waitForTimeout(300);

      // 验证对话框关闭
      await expect(page.locator('.ant-modal')).not.toBeVisible();
    }
  });

  test('输入框可以输入URL', async ({ page }) => {
    const addButton = page.locator('button').filter({ hasText: /添加|新增/i }).first();

    if (await addButton.isVisible()) {
      await addButton.click();
      await page.waitForTimeout(500);

      const input = page.locator('.ant-modal input');
      await input.fill('https://live.bilibili.com/123456');

      // 验证输入值
      await expect(input).toHaveValue('https://live.bilibili.com/123456');

      // 关闭对话框
      await page.locator('.ant-modal-close').click();
    }
  });

  test('默认将 BoyFriend 房间号补全为完整链接', async ({ page }) => {
    let submittedURL = '';
    await page.route('**/api/lives', async (route) => {
      if (route.request().method() !== 'POST') {
        await route.continue();
        return;
      }
      const body = route.request().postDataJSON();
      submittedURL = body[0].url;
      await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
    });
    await page.route('**/api/config', async (route) => {
      if (route.request().method() !== 'PUT') {
        await route.continue();
        return;
      }
      await route.fulfill({ status: 200, contentType: 'application/json', body: '{"err_no":0}' });
    });

    const addButton = page.locator('button').filter({ hasText: /添加|新增/i }).first();
    await expect(addButton).toBeVisible();
    await addButton.click();

    const modal = page.locator('.ant-modal');
    const autoCompleteSwitch = modal.getByRole('switch', { name: '自动补全 BoyFriend 直播间链接' });
    await expect(autoCompleteSwitch).toBeChecked();
    await modal.locator('input').fill('12345');
    await modal.getByRole('button', { name: /确定|OK/i }).click();

    await expect.poll(() => submittedURL).toBe('https://zh.boyfriend.show/12345');
  });
});

test.describe('直播间列表分页测试', () => {
  const createRooms = (length: number) => Array.from({ length }, (_, index) => ({
    id: `pagination-room-${index + 1}`,
    host_name: `anchor-${index + 1}`,
    room_name: `room-${index + 1}`,
    live_url: `https://example.com/${index + 1}`,
    platform_cn_name: '测试平台',
    listening: false,
    recording: false,
    recording_preparing: false,
    initializing: false,
    notify_only: false,
    status: false,
  }));

  test('默认每页 10 条并可切换为每页 20 条', async ({ page }) => {
    const rooms = createRooms(15);
    await page.route('**/api/lives', async (route) => {
      if (route.request().method() === 'GET') {
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify(rooms),
        });
        return;
      }
      await route.continue();
    });

    await page.goto('/');

    const table = page.locator('.live-list-table');
    const rows = table.locator('.ant-table-tbody > tr.ant-table-row');
    await expect(rows).toHaveCount(10);
    await expect(table.locator('.ant-pagination')).toContainText('共 15 个直播间');

    await table.locator('.ant-pagination-options .ant-select').click();
    await page.locator('.ant-select-dropdown:visible .ant-select-item-option').filter({ hasText: /^20/ }).click();

    await expect(rows).toHaveCount(15);
  });

  test('按已保存的排序跨页展开目标房间', async ({ page }) => {
    const rooms = createRooms(24);
    rooms[0].host_name = 'zzz';
    await page.addInitScript(() => {
      localStorage.setItem('liveListSortedInfo', JSON.stringify({ columnKey: 'name', order: 'ascend' }));
    });
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.route('**/api/lives/pagination-room-1', route => route.fulfill({ json: rooms[0] }));
    await page.route('**/api/lives/pagination-room-1/logs*', route => route.fulfill({ json: { lines: [] } }));
    await page.goto('/#/?room=pagination-room-1');
    await expect(page.locator('.ant-pagination-item-active')).toHaveText('3');
    const row = page.locator('#row-live-pagination-room-1');
    await expect(row).toBeInViewport();
    await expect(row.locator('.ant-table-row-expand-icon')).toHaveAttribute('aria-expanded', 'true');
  });

  test.describe('手机触屏', () => {
    test.use({ viewport: { width: 375, height: 667 }, hasTouch: true, isMobile: true });

    test('工具栏对齐，运行状态互斥，翻页和返回顶部可分别点击', async ({ page }) => {
      const rooms = createRooms(34);
      Object.assign(rooms[0], { initializing: true, host_name: '初始化中...' });
      Object.assign(rooms[1], { initializing: true, listening: true });
      Object.assign(rooms[2], { initializing: true, recording: true });
      Object.assign(rooms[3], { notify_only: true, status: true, host_name: 'very-long-host-name-123456789' });
      await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
      await page.goto('/');
      const table = page.locator('.live-list-table');
      const statuses = table.locator('.live-status');
      await expect(statuses.nth(0)).toHaveText('已停止');
      await expect(statuses.nth(1)).toHaveText('同步中');
      await expect(statuses.nth(2)).toHaveText('录制中');
      await expect(table).not.toContainText('初始化');
      await expect(table.getByText('开始录制')).toBeVisible();
      const buttons = page.locator('.live-toolbar-actions > button');
      await expect(buttons).toHaveCount(4);
      const tops = await buttons.evaluateAll(items => items.map(el => el.getBoundingClientRect().top));
      expect(new Set(tops).size).toBe(1);
      expect(await table.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
      const next = table.locator('.ant-pagination-next');
      await next.scrollIntoViewIfNeeded();
      await next.tap();
      await expect(table.locator('.ant-pagination-item-active')).toHaveText('2');
      await table.locator('.ant-pagination-prev').tap();
      await expect(table.locator('.ant-pagination-item-active')).toHaveText('1');
      await table.locator('.ant-pagination-options .ant-select').tap();
      await page.locator('.ant-select-dropdown:visible .ant-select-item-option').filter({ hasText: /^20/ }).tap();
      await expect(table.locator('.ant-table-row')).toHaveCount(20);
      const backTop = page.getByRole('button', { name: '回到顶部' });
      await backTop.scrollIntoViewIfNeeded();
      await backTop.tap();
      await expect(page.locator('.live-toolbar')).toBeInViewport();
    });
  });
});

