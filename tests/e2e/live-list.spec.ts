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
    await expect(modal).not.toBeVisible();
    await addButton.click();
    await autoCompleteSwitch.click();
    await modal.locator('input').fill('https://zh.boyfriend.show/Ab_c-1/profile/?ref=test#about');
    await modal.getByRole('button', { name: /确定|OK/i }).click();
    await expect.poll(() => submittedURL).toBe('https://zh.boyfriend.show/Ab_c-1');
  });
});

test('自动跟随主播改名默认开启且可关闭', async ({ page }) => {
  await page.goto('/#/configInfo?tab=global');
  const toggle = page.getByRole('switch', { name: '自动跟随主播改名' });
  await expect(toggle).toBeChecked();
  await toggle.click();
  await expect(toggle).not.toBeChecked();
});

test('改名后显示新链接且刷新页面不会重复提醒', async ({ page }) => {
  const room = {
    id: 'rename-example', host_name: 'xyz', room_name: 'xyz', original_path: '/abc',
    live_url: 'https://zh.boyfriend.show/xyz', platform_cn_name: '测试平台', listening: true,
  };
  await page.route('**/api/lives', route => route.fulfill({ json: [room] }));
  await page.goto('/');
  const notice = page.getByText(/主播已改名.*abc.*xyz/);
  await expect(notice).toBeVisible();
  await page.reload();
  await expect(page.locator('.live-room-link')).toHaveAttribute('href', room.live_url);
  await expect(notice).toHaveCount(0);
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

  test('选择跨页保留，搜索重置，批量启停只处理状态不同的房间', async ({ page }) => {
    const rooms = createRooms(15);
    rooms[0].listening = true;
    const calls: string[] = [];
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.route('**/api/lives/*/{start,stop}', route => {
      const [, id, action] = route.request().url().match(/lives\/([^/]+)\/(start|stop)$/)!;
      calls.push(id + '/' + action);
      const room = rooms.find(item => item.id === id)!;
      room.listening = action === 'start';
      return route.fulfill({ json: room });
    });
    await page.goto('/');
    const table = page.locator('.live-list-table');
    const bar = page.getByRole('group', { name: '批量操作' });
    await table.getByRole('checkbox', { name: '全选当前页' }).check();
    await expect(bar).toContainText('已选 10 个');
    await table.locator('.ant-pagination-next').click();
    await table.locator('tbody input[type=checkbox]').first().check();
    await expect(bar).toContainText('已选 11 个');
    await table.locator('thead').getByText('主播名称').click();
    await expect(bar).toContainText('已选 11 个');
    await page.getByRole('searchbox').fill('anchor-1');
    await expect(bar).toHaveCount(0);
    await table.getByRole('checkbox', { name: '选择 anchor-1', exact: true }).press('Space');
    await bar.getByText('全选匹配结果', { exact: false }).click();
    await expect(bar).toContainText('已选 7 个');
    await bar.getByText('开启监控').click();
    await expect(page.getByRole('dialog')).toContainText('跳过 1 个');
    await page.getByText('确认执行').click();
    await expect(bar).toHaveCount(0);
    expect(calls).toEqual(rooms.slice(9).map(room => room.id + '/start'));
    await expect(table.locator('.live-status').getByText('监控中')).toHaveCount(7);
    await table.getByRole('checkbox', { name: '全选当前页' }).check();
    await expect(bar.getByRole('button', { name: '开启监控' })).toBeDisabled();
    await bar.getByText('停止监控').click();
    await page.getByText('确认执行').click();
    await expect(bar).toHaveCount(0);
    expect(calls.slice(6)).toEqual([rooms[0], ...rooms.slice(9)].map(room => room.id + '/stop'));
  });

  test('刷新时保留仍存在的选择，新房间不自动选中', async ({ page }) => {
    let rooms = createRooms(12);
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.goto('/');
    const table = page.locator('.live-list-table');
    const bar = page.locator('.live-batch');
    await table.getByRole('checkbox', { name: '全选当前页' }).check();
    await bar.getByText('全选所有房间', { exact: false }).click();
    await expect(bar).toContainText('已选 12 个');
    rooms = createRooms(13).slice(1).reverse();
    await page.locator('.live-toolbar-actions > button').nth(1).click();
    await expect(bar).toContainText('已选 11 个');
    await expect(table.getByRole('checkbox', { name: '选择 anchor-13' })).not.toBeChecked();
    await expect(table.getByRole('checkbox', { name: '选择 anchor-12' })).toBeChecked();
  });

  test('全选匹配状态的所有页，取消删除无请求，失败后仅保留失败房间', async ({ page }) => {
    let rooms = createRooms(15);
    rooms.slice(2).forEach(room => { room.listening = true; });
    const removed: string[] = [];
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.route('**/api/lives/*', route => {
      if (route.request().method() !== 'DELETE') return route.abort();
      const id = route.request().url().split('/').pop()!;
      removed.push(id);
      if (id === 'pagination-room-4') return route.fulfill({ status: 400, json: { err_msg: '模拟失败' } });
      rooms = rooms.filter(item => item.id !== id);
      return route.fulfill({ json: { err_no: 0 } });
    });
    await page.goto('/');
    const table = page.locator('.live-list-table');
    const bar = page.locator('.live-batch');
    await table.getByRole('checkbox', { name: '全选当前页' }).check();
    await bar.getByText('全选所有房间', { exact: false }).click();
    await expect(bar).toContainText('已选 15 个');
    await table.locator('.ant-table-filter-trigger').last().click();
    const menu = page.locator('.ant-table-filter-dropdown');
    await menu.getByText('监控中').click();
    await menu.getByRole('button', { name: /确\s*定|OK/ }).click();
    await expect(bar).toHaveCount(0);
    await table.getByRole('checkbox', { name: '全选当前页' }).check();
    await bar.getByText('全选匹配结果', { exact: false }).click();
    await expect(bar).toContainText('已选 13 个');
    await bar.getByText('批量删除').click();
    const dialog = page.getByRole('dialog');
    await expect(dialog.locator('li')).toHaveCount(13);
    await dialog.getByRole('button', { name: /取\s*消/ }).click();
    await expect(dialog).toHaveCount(0);
    expect(removed).toEqual([]);
    await bar.getByText('批量删除').click();
    await dialog.getByText('确认删除').click();
    await expect(dialog).toContainText('模拟失败');
    expect(removed).toEqual(createRooms(15).slice(2).map(room => room.id));
    await dialog.getByText('知道了').click();
    await expect(bar).toContainText('已选 1 个');
    await expect(table.getByRole('checkbox', { name: '选择 anchor-4' })).toBeChecked();
    await bar.getByText('取消选择').click();
    await expect(bar).toHaveCount(0);
  });

  test('搜索全部分页，支持昵称、原名、标题、平台、房间号和链接', async ({ page }) => {
    const rooms = createRooms(24);
    Object.assign(rooms[23], {
      nick_name: '小橙', host_name: 'ExampleHost', room_name: '夜间音乐',
      platform_cn_name: '特别平台', live_url: 'https://zh.boyfriend.show/abc12345',
    });
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.goto('/');
    const search = page.getByRole('searchbox', { name: '搜索已添加的直播间' });
    const table = page.locator('.live-list-table');
    const rows = table.locator('tr.ant-table-row');
    await table.locator('.ant-pagination-next').click();
    for (const query of ['  eXaMpLeHoSt  ', '小橙', '音乐', '特别平台', '12345', 'https://zh.boyfriend.show/abc12345/profile']) {
      await search.fill(query);
      await expect(rows).toHaveCount(1);
      await expect(rows.first()).toHaveAttribute('id', 'row-live-pagination-room-24');
    }
    await search.fill('没有这个房间');
    await expect(table.getByText('未找到匹配的直播间')).toBeVisible();
    await page.locator('.live-room-search .ant-input-clear-icon').click();
    await expect(rows).toHaveCount(10);
    await expect(table.locator('.ant-pagination-item-active')).toHaveText('1');
    await expect(table.locator('.ant-pagination')).toContainText('共 24 个直播间');
  });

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

  test('桌面端名称正序、倒序和翻页保持列宽，长标题不遮挡错误提示', async ({ page }) => {
    const rooms = createRooms(14);
    const title = '很长的直播间名称'.repeat(20);
    Object.assign(rooms[0], { host_name: 'zzz'.repeat(30), room_name: title, last_error: '资料未同步' });
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.goto('/');
    const table = page.locator('.live-list-table');
    const name = table.locator('thead').getByText('主播名称', { exact: true });
    const widths = () => table.locator('.ant-table-thead th').evaluateAll(cells =>
      cells.map(cell => cell.getBoundingClientRect().width));
    const first = table.locator('tr.ant-table-row').first();
    await name.click();
    await expect(first).toContainText('anchor-10');
    const initial = await widths();
    expect(initial).toHaveLength(7);
    expect(initial[6]).toBeGreaterThanOrEqual(300);
    const content = table.locator('.ant-table-content');
    expect(await content.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
    await name.click();
    await expect(first).toContainText(rooms[0].host_name);
    expect(await widths()).toEqual(initial);
    await expect(first.locator('.live-room-link')).toHaveAttribute('title', title);
    await expect(first.locator('.live-room-title .anticon')).toBeVisible();
    await table.locator('.ant-pagination-next').click();
    await expect(table.locator('.ant-pagination-item-active')).toHaveText('2');
    expect(await widths()).toEqual(initial);
  });

  test('状态排序区分全部运行状态，切换排序从第一页开始且刷新后保留', async ({ page }) => {
    const rooms = createRooms(12);
    Object.assign(rooms[1], { listening: true, notify_only: true });
    Object.assign(rooms[3], { listening: true, initializing: true });
    Object.assign(rooms[5], { listening: true, recording: true });
    Object.assign(rooms[7], { listening: true, recording_preparing: true });
    Object.assign(rooms[9], { listening: true });
    await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
    await page.goto('/');
    const table = page.locator('.live-list-table');
    const status = table.locator('thead').getByText('运行状态', { exact: true });
    const tags = table.locator('.live-status .ant-tag:first-child');
    await table.locator('.ant-pagination-next').click();
    await status.click();
    const desc = ['录制中', '录制准备中', '监控中', '监控中', '同步中', ...Array(7).fill('已停止')];
    await expect(table.locator('.ant-pagination-item-active')).toHaveText('1');
    await expect(tags).toHaveText(desc.slice(0, 10));
    await status.click();
    const asc = [...desc].reverse();
    await expect(tags).toHaveText(asc.slice(0, 10));
    await page.reload();
    await expect(tags).toHaveText(asc.slice(0, 10));
    await table.locator('.ant-pagination-next').click();
    await expect(tags).toHaveText(asc.slice(10));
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

    test('手机端批量操作栏随列表滚动，勾选不展开房间', async ({ page }) => {
      const rooms = createRooms(16);
      rooms[1].host_name = '测试房间';
      await page.route('**/api/lives', route => route.fulfill({ json: rooms }));
      await page.goto('/');
      const table = page.locator('.live-list-table');
      await table.getByRole('checkbox', { name: '选择 anchor-1', exact: true }).tap();
      await expect(table.locator('.ant-table-expanded-row')).toHaveCount(0);
      const bar = page.locator('.live-batch');
      await expect(bar).toBeInViewport();
      await page.setViewportSize({ width: 320, height: 640 });
      const host = table.locator('tbody .live-host').nth(1);
      await expect(host).toContainText('测试房间');
      expect(await host.evaluate(el => el.clientWidth >= 40)).toBe(true);
      expect(await table.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
      await expect(bar).toBeInViewport();
      await bar.getByText('全选所有房间', { exact: false }).tap();
      await expect(bar).toContainText('已选 16 个');
      await table.locator('.ant-pagination-next').tap();
      await expect(table.getByRole('checkbox', { name: '全选当前页' })).toBeChecked();
      await expect(bar).toBeInViewport();
      expect(await bar.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
      await bar.getByText('取消选择').tap();
      await expect(bar).toHaveCount(0);
    });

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
      const search = page.getByRole('searchbox', { name: '搜索已添加的直播间' });
      await expect(search).toBeVisible();
      await search.fill('anchor-34');
      await expect(table.locator('tr.ant-table-row')).toHaveCount(1);
      await page.locator('.live-room-search .ant-input-clear-icon').tap();
      await expect(table.locator('tr.ant-table-row')).toHaveCount(10);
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

