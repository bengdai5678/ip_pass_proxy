(() => {
  'use strict';

  const paths = {
    home: '<path d="m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1Z"/>',
    grid: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
    proxy: '<rect x="3" y="3" width="18" height="6" rx="2"/><rect x="3" y="15" width="18" height="6" rx="2"/><path d="M7 6h.01M7 18h.01M12 9v6"/>',
    globe: '<circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18M5 7h14M5 17h14"/>',
    users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/><circle cx="9" cy="7" r="4"/>',
    user: '<circle cx="12" cy="7" r="4"/><path d="M4 21v-2a5 5 0 0 1 5-5h6a5 5 0 0 1 5 5v2"/>',
    settings: '<path d="m9.5 3-.7 3a7 7 0 0 0-1.7 1L4 6.3l-2 3.4 2.3 2a7 7 0 0 0 0 2l-2.3 2 2 3.4 3.1-.7a7 7 0 0 0 1.7 1l.7 3h4.9l.7-3a7 7 0 0 0 1.7-1l3.1.7 2-3.4-2.3-2a7 7 0 0 0 0-2l2.3-2-2-3.4-3.1.7a7 7 0 0 0-1.7-1l-.7-3Z"/><circle cx="12" cy="12.7" r="3"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    upload: '<path d="M12 16V3m-5 5 5-5 5 5M4 16v4a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-4"/>',
    download: '<path d="M12 3v13m-5-5 5 5 5-5M4 16v4a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-4"/>',
    arrow: '<path d="M5 12h14m-5-5 5 5-5 5"/>',
    chevron: '<path d="m9 5 7 7-7 7"/>',
    down: '<path d="m6 9 6 6 6-6"/>',
    search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 5 5"/>',
    copy: '<rect x="8" y="8" width="12" height="13" rx="2"/><path d="M16 8V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h3"/>',
    refresh: '<path d="M20 7v5h-5M4 17v-5h5M6.4 5.6A8 8 0 0 1 20 12M4 12a8 8 0 0 0 13.6 6.4"/>',
    check: '<path d="m5 12 4 4L19 6"/>',
    shield: '<path d="M12 3 3 6v6c0 5 9 9 9 9s9-4 9-9V6Z"/><path d="m8 12 3 3 5-6"/>',
    activity: '<path d="M2 12h5l3-9 4 18 3-9h5"/>',
    traffic: '<path d="M8 3v18m-4-4 4 4 4-4M16 21V3m-4 4 4-4 4 4"/>',
    close: '<path d="m6 6 12 12M18 6 6 18"/>',
    delete: '<path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7"/>',
    edit: '<path d="m16 3 5 5L9 20l-6 1 1-6Zm-3 3 5 5"/>',
    power: '<path d="M12 2v10M5 5a9 9 0 1 0 14 0"/>',
    key: '<circle cx="8" cy="15" r="5"/><path d="m12 11 8-8m-3 3 3 3m-6 0 3 3"/>',
    logout: '<path d="M9 21H4V3h5M9 12h12m-4-4 4 4-4 4"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6m0-10h.01"/>',
    alert: '<path d="m12 3 10 18H2Z"/><path d="M12 9v5m0 3h.01"/>',
    cpu: '<rect x="6" y="6" width="12" height="12" rx="2"/><rect x="9" y="9" width="6" height="6" rx="1"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>',
    lock: '<rect x="4" y="10" width="16" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3M12 14v3"/>',
    eye: '<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>',
    menu: '<path d="M4 6h16M4 12h16M4 18h16"/>',
    mail: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m3 6 9 7 9-7"/>',
    bolt: '<path d="m13 2-9 12h7l-1 8 10-12h-7Z"/>',
  };
  const icon = (name, extra = '') => `<svg class="icon ${extra}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths[name] || paths.info}</svg>`;
  const esc = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const app = document.querySelector('#app');
  const modalRoot = document.querySelector('#modal-root');
  const state = {user: null, registrationEnabled: true, setupRequired: false, authMode: 'login', page: 'overview', proxies: [], selected: new Set(), search: '', filter: 'all', scope: 'own', pageIndex: 1, dashboard: {}, users: [], bridges: [], subscriptions: [], bridgeSelected: new Set(), bridgeSearch: '', bridgeSubscription: 'all', bridgeFilter: 'all', bridgePageIndex: 1, bridgeMatchedSources: [], bridgeChecking: new Set(), bridgeCheckProgress: null, subscriptionSearch: '', subscriptionMatches: null, serverNodes: [], serverStatus: {}, serverSearch: '', serverFilter: 'all', serverPageIndex: 1, settings: {}, core: {}, relay: {}, loadId: 0, busy: false};
  const pageSize = 20;
  const bridgePageSize = 20;
  // The address the workspace probes when the operator has not configured one.
  const DEFAULT_CHECK_URL = 'http://api.ipify.org?format=json';
  state.serverSelected = new Set();
  state.userSelected = new Set();
  state.userPageIndex = 1;
  state.invitations = [];
  state.invitationPageIndex = 1;
  state.invitationSearch = '';
  state.invitationRequired = true;
  state.bridgeCheckScope = 'node';
  let modalFocus = null;
  let searchTimer;
  let bridgeSearchTimer;
  let sourceSearchTimer;
  let bridgeSearchVersion = 0;
  let sourceSearchVersion = 0;
  let serverSearchTimer;
  let serverDetectionVersion = 0;
  let serverExportVersion = 0;
  let serverExportData = null;
  let invitationVersion = 0;
  let workspaceVersion = 0;
  let activeBatchCheck = null;
  state.proxyCheckProgress = null;

  const brand = () => '<div class="brand"><img src="/brand.svg" alt="织路 WeaveRoute"><div><strong>织路 WeaveRoute</strong><small>WEAVE MANY INTO ONE</small></div></div>';
  const admin = () => state.user?.role === 'admin';
  const num = value => { const number = Number(value || 0); return Number.isFinite(number) ? number.toLocaleString('zh-CN') : '—'; };
  const date = value => value ? new Date(value).toLocaleString('zh-CN', {month:'2-digit', day:'2-digit', hour:'2-digit', minute:'2-digit', hour12:false}) : '尚未检测';
  const fullDate = value => value ? new Date(value).toLocaleDateString('zh-CN') : '—';
  const expiryDate = value => value ? new Date(value).toLocaleString('zh-CN', {year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hour12:false}) : '尚未激活';
  const durationLabel = seconds => seconds == null ? '永久' : seconds >= 86400 && seconds % 86400 === 0 ? `${num(seconds / 86400)} 天` : seconds >= 3600 && seconds % 3600 === 0 ? `${num(seconds / 3600)} 小时` : seconds >= 60 && seconds % 60 === 0 ? `${num(seconds / 60)} 分钟` : `${num(seconds)} 秒`;
  const accessLabel = user => {
    if(user.role === 'admin' || user.accessPermanent)return '永久有效';
    if(!user.accessExpiresAt)return '尚未激活';
    const remaining = new Date(user.accessExpiresAt).getTime() - Date.now();
    if(user.accessState === 'expired' || remaining <= 0)return '已到期';
    const minutes = Math.max(1,Math.ceil(remaining / 60000));
    return minutes >= 1440 ? `剩余 ${Math.floor(minutes / 1440)} 天 ${Math.floor(minutes % 1440 / 60)} 小时` : minutes >= 60 ? `剩余 ${Math.floor(minutes / 60)} 小时 ${minutes % 60} 分钟` : `剩余 ${minutes} 分钟`;
  };
  const bytes = value => { const n = Number(value || 0); if (n < 1024) return `${num(n)} B`; const units = ['KB','MB','GB','TB']; const i = Math.min(Math.floor(Math.log(n) / Math.log(1024)) - 1, 3); return `${(n / 1024 ** (i + 1)).toFixed(1)} ${units[i]}`; };
  const btn = (label, action, type = '', glyph = '', attrs = '') => `<button type="button" class="btn ${type}" data-action="${action}" ${attrs}>${glyph ? icon(glyph) : ''}${label}</button>`;
  const iconBtn = (label, action, glyph, id, extra = '', attrs = '') => `<button type="button" class="icon-btn ${extra}" title="${label}" aria-label="${label}" data-action="${action}" ${id ? `data-id="${esc(id)}"` : ''} ${attrs}>${icon(glyph)}</button>`;
  const ready = proxy => proxy.enabled && ['ready','ok','online'].includes(proxy.status);
  const failed = proxy => proxy.enabled && ['error','failed','unavailable'].includes(proxy.status);
  const protocolLabel = type => type === 'auto' ? '自动识别' : String(type || '').toUpperCase();
  // The interface uses three words: shared, leased and pinned. A record that
  // carries the older "individual" is treated as leased, and a record without
  // a word falls back to the presence of an individual port.
  const endpointMode = proxy => {
    const raw = String(proxy.endpointMode || '').toLowerCase();
    if (raw === 'individual') return 'leased';
    if (raw === 'shared' || raw === 'leased' || raw === 'pinned') return raw;
    return proxy.localPort ? (proxy.fixedPort ? 'pinned' : 'leased') : 'shared';
  };
  const endpointModeLabel = proxy => ({shared:'共享入口', leased:'独立端口 · 空闲回收', pinned:'独立端口 · 固定'})[endpointMode(proxy)] || '共享入口';
  const endpointModeClass = proxy => endpointMode(proxy) === 'shared' ? 'blue' : endpointMode(proxy) === 'pinned' ? 'purple' : 'pending';
  const portConflict = proxy => Boolean(proxy.localPort && proxy.portError);
  const statusBadge = proxy => !proxy.enabled ? '<span class="badge">已停用</span>' : proxy.checkRequestError ? '<span class="badge pending">检测未完成</span>' : ready(proxy) ? '<span class="badge success">可用</span>' : failed(proxy) ? '<span class="badge error">检测失败</span>' : `<span class="badge pending">${proxy.type === 'auto' ? '待识别' : '待检测'}</span>`;
  const messages = {
    'Please sign in to continue.': '登录已过期，请重新登录。',
    'Email or password is incorrect, or the account is disabled.': '邮箱或密码不正确，或账户已被停用。',
    'Registration is currently closed.': '注册暂未开放，请联系管理员。',
    'Administrator access is required.': '当前账户没有管理员权限。',
    'Too many login attempts. Try again in one minute.': '登录尝试过于频繁，请一分钟后重试。',
    'Enable the proxy and its account before exporting an endpoint.': '请先启用代理及其账户，再复制或导出入口。',
    'An endpoint has not been bound. Check proxy status before exporting.': '入口尚未完成监听，请先检查代理状态。',
    'Initial setup has already been completed.': '管理员已完成初始化，请刷新后登录。',
    'Request body is too large.': '导入内容过大，请分批导入。',
    'Select up to 1000 proxy records.': '每次最多操作 1,000 条代理，请分批进行。',
    'Password must contain 8 to 128 characters.': '密码需要 8–128 个字符。',
    'Name must contain 1 to 60 characters.': '称呼需要 1–60 个字符。',
    'Enter a valid email address.': '请输入有效的邮箱地址。',
    'This email address is already registered.': '这个邮箱已注册，请直接登录。',
    'Current password is incorrect.': '当前密码不正确，请重新输入。',
    'The account changed. Sign in again before changing your password.': '账户状态已更新，请重新登录后修改密码。',
    'The last active administrator cannot be disabled or demoted.': '至少需要保留一个启用的管理员账户。',
    'A valid invitation code is required.': '请输入管理员提供的有效邀请码。',
    'A valid unused activation code is required.': '请输入未使用且已启用的激活码；已用激活码不能再次使用。',
    'Email, password or activation code is incorrect, or the account is disabled or expired.': '邮箱或密码不正确，或账户已停用、未激活、已到期。已到期账户请填写新的激活码续期。',
    'Activation duration must be permanent or 1 to 315360000 seconds.': '请选择永久，或填写不超过 3,650 天的使用时长。',
    'Activation quantity must be an integer between 1 and 1000.': '生成数量需要填写 1–1,000 的整数。',
    'Activation quantity must be 1 to 1000.': '生成数量需要填写 1–1,000 的整数。',
    'Account access has expired. Enter a new activation code to renew.': '账户使用时长已到期，请填写新的激活码续期登录，原账户数据会保留。',
    'This account cannot be activated.': '仅启用中的普通用户可以补充时长，请先启用账户。',
    'A permanent account does not need a limited activation code.': '该账户已永久有效，无需消耗限时激活码。',
    'Administrator accounts do not require activation.': '管理员账户无需激活。',
    'Activation was applied. Some forwarding listeners could not be restored; check their status in proxy management.': '时长已成功兑换，部分转发端口尚未恢复，请在代理管理查看状态，无需再次使用该激活码。',
    'Activation was applied, but the account duration has already expired. Use a new activation code to renew.': '激活码已成功兑换，但使用时长已到期。该码已使用，请换一个新的激活码续期。',
    'Activation was applied, but a login session could not be created. Try signing in again without reusing the code.': '激活码已成功兑换，但登录尚未完成。请清空激活码重新登录，无需再次兑换。',
    'Email, password or invitation code is incorrect, or the account is disabled.': '邮箱、密码或邀请码不正确，或账户已被停用。',
    'Invitation code is invalid or disabled.': '邀请码不存在或已停用，请联系管理员。',
    'Invitation code does not match this account.': '请使用注册时绑定的邀请码，或联系管理员调整。',
    'The current account cannot be deleted.': '不能删除当前登录账户。',
    'The last active administrator cannot be deleted.': '至少需要保留一个启用的管理员账户。',
    'Invitation not found.': '激活码已使用或已删除，请刷新后重试。',
    'Invitation was not found.': '激活码已使用或已删除，请刷新后重试。',
    'Invitation code must contain 8 to 128 letters, digits, underscores or hyphens.': '邀请码需要 8–128 位，只能包含字母、数字、下划线或连字符。',
    'Select an enabled invitation code for this account.': '请为账户绑定一个已启用的邀请码。',
    'Account is disabled or its invitation is invalid.': '账户已停用或邀请码已失效，请联系管理员。',
    'Invalid proxy server address.': '代理服务器地址格式不正确。',
    'Invalid IPv6 address.': 'IPv6 地址格式不正确。',
    'Proxy port must be an integer.': '代理端口需要填写整数。',
    'Proxy port must be between 1 and 65535.': '代理端口需要在 1–65535 之间。',
    'Invalid URL credential encoding.': '代理 URL 中的认证信息编码不正确。',
    'Only HTTP and SOCKS5 proxies are supported.': '当前支持 HTTP 和 SOCKS5 代理。',
    'Only HTTP, HTTPS and SOCKS5 proxies are supported.': '当前支持 HTTP、HTTPS 和 SOCKS5 代理。',
    'Only HTTP, HTTPS, SOCKS5 and auto proxies are supported.': '当前支持 HTTP、HTTPS、SOCKS5 代理，也可以自动识别未标注的协议。',
    'Invalid proxy URL.': '代理 URL 格式不正确，请检查地址和端口。',
    'Proxy URL must not include a path, query or fragment.': '代理地址不应包含路径、查询参数或 # 片段。',
    'Use http://host:port, socks5://user:pass@host:port or host:port:user:pass.': '请使用 http://地址:端口、socks5://用户名:密码@地址:端口，或 地址:端口:用户名:密码 格式。',
    'Use user:pass@host:port or host:port@user:pass with a valid endpoint.': '请检查地址和端口，可使用 用户名:密码@地址:端口 或 地址:端口@用户名:密码。',
    'Use host:port:user:pass, user:pass@host:port, host:port@user:pass or a proxy URL.': '无法识别这一行，请使用上方四种格式，并检查地址与端口。',
    'Ambiguous proxy format. Use an explicit http://, https:// or socks5:// URL.': '这一行的地址与账户无法明确区分，请使用 http://、https:// 或 socks5:// 完整代理 URL。',
    'Proxy credentials must be at most 255 bytes.': '代理用户名和密码最多为 255 字节。',
    'A username is required when a password is supplied.': '填写代理密码时，也需要填写用户名。',
    'No enabled overseas relay is selected; ask the administrator to configure one': '尚未配置可用的境外中转，请联系管理员添加并选择中转节点。',
    'No valid overseas relay configured': '尚未配置有效的境外中转。',
    'Proxy connection timed out': '代理连接超时，请检查中转与原代理。',
    'Connection closed during handshake': '建立连接时被对端关闭，请检查节点状态与认证信息。',
    'Upstream SOCKS5 authentication rejected': '上游 SOCKS5 代理拒绝了认证方式。',
    'Upstream SOCKS5 credentials rejected': '上游 SOCKS5 代理的用户名或密码不正确。',
    'Invalid upstream SOCKS5 credentials': '上游 SOCKS5 认证信息格式不正确。',
    'Proxy is disabled': '代理已停用，请先启用。',
    'Account is disabled': '所属账户已停用，请联系管理员。',
    'Account is disabled.': '账户已停用，请联系管理员。',
    'Check endpoint did not return a valid exit IP': '链路已返回响应，但检测地址未提供有效出口 IP。',
    'Import an airport node before starting Mihomo': '请先导入中转节点，再启动共享转发核心。',
    'Set an existing Mihomo executable path in system settings': '请在系统设置中填写有效的核心程序路径。',
    'The administrator has stopped Mihomo; start it before using airport nodes': '共享转发核心已停止，请管理员启动后再使用中转节点。',
    'The selected airport node is not available': '所选中转节点当前不可用，请检查核心状态或更换节点。',
    'Please provide a subscription or node links': '请填写订阅地址或粘贴节点配置。',
    'Subscription exceeds 2 MB': '订阅超过 2 MB，请分批导入。',
    'Subscription URL must use HTTP or HTTPS': '订阅地址需要以 http:// 或 https:// 开头。',
    'Use a Clash YAML subscription for this protocol': '此协议请通过 Clash YAML 配置导入。',
    'Plugin links require a Clash YAML subscription': '带插件的节点请通过 Clash YAML 配置导入。',
    'Invalid Shadowsocks link': 'Shadowsocks 链接格式不正确。',
    'Missing Shadowsocks cipher': 'Shadowsocks 链接缺少加密方式。',
    'Selected relay does not exist.': '所选中转节点已不存在，请重新选择。',
    'Unsupported export format.': '所选导出格式暂不可用，请刷新后重试。',
    'Unsupported export protocol.': '请选择 HTTP 或 SOCKS5 入口协议。',
    'Invalid check URL.': '检测地址格式不正确，请填写 HTTP 或 HTTPS 地址。',
    'Invalid check URL': '检测地址格式不正确，请填写 HTTP 或 HTTPS 地址。',
    'Check URL must use HTTP or HTTPS.': '检测地址需要使用 HTTP 或 HTTPS 协议。',
    'Invalid upstream SOCKS5 greeting': '上游返回了无法识别的 SOCKS5 握手响应。',
    'Invalid upstream HTTP response': '上游返回了无法识别的 HTTP 响应。',
    'Unsupported relay or upstream protocol': '中转或原代理协议不受支持。',
    'Client network socket disconnected before secure TLS connection was established': 'TLS 握手完成前，对端关闭了连接。',
    'socket hang up': '对端中断了连接。',
    'read ECONNRESET': '读取时连接被对端重置（ECONNRESET）。',
    'write ECONNRESET': '发送时连接被对端重置（ECONNRESET）。',
    'certificate has expired': '服务器证书已过期。',
    'self-signed certificate': '服务器使用了未受信任的自签名证书。',
    'unable to verify the first certificate': '无法验证服务器证书链。',
    'Response headers exceed limit': '代理响应头超出大小限制。',
    'Check response exceeds limit': '检测响应超出大小限制。',
    'Listener settings cannot change while connections are active.': '当前有连接正在使用入口，暂时不能修改监听地址或共享端口。现有连接未受影响，设置尚未保存。',
    'Select at least one enabled relay candidate.': '请先选择至少一个已启用的中转候选节点。',
    'Select at least one permitted relay candidate for automatic mode.': '自动优选需要至少一个候选节点，请先勾选后保存。',
    'Select up to 50 relay candidates.': '最多选择 50 个候选节点，请取消部分选择。',
    'Every relay candidate must be an enabled node.': '候选节点中有已停用的节点，请刷新后重新选择。',
    'Relay mode must be manual or auto.': '请选择固定节点或自动优选。',
    'Automatic relay service is unavailable.': '自动优选服务暂不可用，请刷新状态或联系管理员。',
    'No healthy relay candidate is available': '候选节点尚未恢复可用，系统正在复检；这不代表原代理已失效。',
    'No healthy authorized standby relay is available': '本次连接没有找到可用的备用中转，系统正在复检候选节点。',
    'No authorized standby relay is available; all candidates were attempted': '本次连接已尝试全部中转候选，均未能接通；系统将继续复检，不会无限等待。',
    'Relay recovery timed out': '本次中转故障恢复已达到等待时限，请重试；系统会继续复检候选节点。',
    'Relay connection timed out': '当前中转连接超时，自动优选会在本次等待时限内尝试其他候选。',
    'Relay selection timed out': '本次选择中转已达到等待时限，请重试；原代理是否可用需检测完整链路。',
    'No enabled relay candidate is configured; select overseas candidates': '尚未配置已启用的中转候选，请先勾选候选节点。',
    'No enabled overseas relay is selected': '尚未选定已启用的中转节点，请检查中转设置。',
    'Automatic relay fallback is disabled in manual mode': '当前为固定节点模式，本次连接不会自动改用其他中转。',
    'The relay selector is shutting down': '中转选择服务正在关闭，请待服务恢复后重试。',
    'The selected relay changed while the connection was being prepared; reconnect': '建立连接期间中转配置已变更，请重新连接。',
    'Proxy listener must be an IPv4 or IPv6 address.': '监听地址需要是有效的 IP，例如 127.0.0.1 或 0.0.0.0。',
    'Cannot change proxy listeners while connections are active': '当前有连接正在使用入口，暂时不能修改监听地址或共享端口。',
    'Shared proxy port conflicts with an individual proxy listener': '共享端口与现有独立代理端口冲突，请选择其他端口。',
    'The individual port has active connections; retry after they finish': '这个独立端口仍有活跃连接，暂时不能释放。现有连接不会被中断，请稍后再试。',
    'Previous individual connections are still draining; retry when they finish': '旧独立端口的连接仍在结束处理中，请待连接结束后重试。',
    'Proxy or account is disabled': '代理或所属账户已停用，请先启用再申请端口。',
    'Acquire an individual port before changing retention.': '请先申请独立端口，再调整回收方式。',
    'Unsupported port action.': '端口操作不受支持，请刷新页面后重试。',
    'Unsupported endpoint mode.': '请选择共享入口或独立端口。',
    'Unsupported endpoint protocol.': '请选择 HTTP、SOCKS5 或 SOCKS5H 入口协议。',
    'The proxy gateway is shutting down': '代理网关正在关闭，请待服务恢复后重试。',
    'Port exclusions must be comma-separated ports or ascending ranges between 1 and 65535.': '避让清单需要填写 1–65535 的端口或从小到大的范围，并以英文逗号分隔，例如 23000,24000-24010。',
    'Subscription name must contain 1 to 120 printable characters.': '订阅名称需要 1–120 个字符，不能包含换行或控制字符。',
    'Subscription was not found.': '该订阅已不存在，请刷新后重新选择。',
    'Enter a valid subscription URL.': '请输入有效的 HTTP 或 HTTPS 订阅地址。',
    'Enter a subscription address or name.': '请输入订阅地址或名称，长度不要超过 4,096 个字符。',
    'Select between 1 and 1000 nodes.': '请每次选择 1–1,000 个节点。',
    'Select between 1 and 1000 nodes': '请每次选择 1–1,000 个节点。',
    'A selected node was not found.': '部分所选节点已不存在，请刷新后重新选择。',
    'Node speed-test service is unavailable.': '节点测速服务暂不可用，请刷新后重试。',
    'Select a valid node ID': '请重新选择有效的节点。',
    'Node not found': '该节点已不存在，请刷新列表。',
    'Enable the node before running a speed test': '请先启用此节点，再进行测速。',
    'Import an enabled customer proxy before node speed tests': '请先导入并启用一条原代理，再检测完整中转链路。',
    'Node was removed or disabled during the speed test': '测速期间节点被删除或停用，本次结果不再生效。',
    'The customer proxy or its account was disabled during the speed test': '测速期间原代理或所属账户被停用，本次结果不再生效。',
    'The complete proxy chain did not pass the speed test': '完整代理链路检测未通过，请检查节点和原代理。',
    'Server node service is unavailable.': '服务器节点服务暂不可用，请刷新后重试。',
    'Server node was not found.': '该服务器节点已不存在，请刷新列表。',
    'Server node not found': '该服务器节点已不存在，请刷新列表。',
    'Enable the server node and its administrator account before exporting.': '请先启用服务器节点及所属管理员账户，再复制配置。',
    'The server node listener is unavailable. Resolve its port error before exporting.': '节点端口尚未成功监听，请先解决显示的端口冲突。',
    'The server node port is already in use by another service; choose another port': '该端口已被其他项目或服务占用，请换一个端口，或填 0 自动分配。现有服务未受影响。',
    'This port is reserved by another platform listener; choose a different port': '该端口已被平台其他入口保留或占用，请换一个端口，或填 0 自动分配。已有入口未受影响。',
    'The listening address is not assigned to this server': '监听地址不属于这台服务器，请使用 :: 或 0.0.0.0。',
    'The server cannot listen on this port': '当前服务无法监听此端口，请检查端口权限或更换端口。',
    'Unable to start the server node listener': '服务器节点监听未能启动，请检查监听地址和端口。',
    'Server node name must contain 1 to 120 printable characters': '节点名称需要 1–120 个字符，不能包含换行或控制字符。',
    'Server node name must contain 1 to 120 printable characters.': '节点名称需要 1–120 个字符，不能包含换行或控制字符。',
    'Server node port must be an integer between 0 and 65535': '接入端口需要填写 0–65535 的整数，0 表示自动分配。',
    'Listening address must be an IPv4 or IPv6 address': '监听地址需要填写有效 IP，例如 :: 或 0.0.0.0。',
    'Server node listener must be an IPv4 or IPv6 address.': '监听地址需要填写有效 IP，例如 :: 或 0.0.0.0。',
    'Enter a valid IPV4 address': '请输入有效的 IPv4 地址。',
    'Enter a valid IPV6 address': '请输入有效的 IPv6 地址。',
    'Enter a valid server hostname': '请输入有效的接入域名。',
    'Server hostname must be a DNS name': '接入域名需要填写域名，IP 地址请填在对应的 IPv4／IPv6 栏。',
    'Server node credentials must contain 1 to 255 bytes without control characters': '接入账密最长 255 字节，不能包含控制字符，用户名不能包含冒号。',
    'Server node password must contain 8 to 128 characters': '接入密码需要 8–128 个字符。',
    'Server proxy credentials are unavailable.': '节点接入凭据暂不可用，请刷新后重试。',
    'Configure an IPv4, IPv6 or hostname address before exporting.': '请先填写至少一个接入 IP 或域名，再导出配置。',
    'The server node has active connections; retry listener changes after they finish': '节点当前有活跃连接，请待连接结束后再修改监听地址或端口。',
  };
  const errorStages = {
    'Relay selection': '选择境外中转',
    'Relay connection': '连接境外中转',
    'Relay tunnel to customer proxy': '中转连接原代理',
    'Customer proxy TLS': '原代理 TLS 握手',
    'Customer proxy': '原代理连接',
    'Target TLS': '目标地址 TLS 握手',
    'Exit check HTTP request': '发送出口检测请求',
    'Exit check HTTP response': '读取出口检测响应',
    'Exit check IP body': '读取出口 IP',
    'SOCKS5 greeting': 'SOCKS5 协议握手',
    'SOCKS5 authentication reply': 'SOCKS5 认证响应',
    'SOCKS5 CONNECT request': '发送 SOCKS5 连接请求',
    'SOCKS5 CONNECT reply': 'SOCKS5 连接响应',
    'SOCKS5 CONNECT bound address': '读取 SOCKS5 绑定地址',
    'SOCKS5 bound address': '读取 SOCKS5 绑定地址',
    'HTTP CONNECT request': '发送 HTTP 隧道请求',
    'HTTP CONNECT status': '读取 HTTP 隧道状态',
    'HTTP CONNECT headers': '读取 HTTP 隧道响应头',
    'SOCKS5': 'SOCKS5 识别',
    'HTTP': 'HTTP 识别',
    'HTTPS': 'HTTPS 识别',
  };
  function humanError(value) {
    const message = String(value || '请求未能完成，请稍后重试。');
    if (messages[message]) return messages[message];
    for (const [stage, label] of Object.entries(errorStages)) {
      if (message.startsWith(`${stage}: `)) return `${label}：${humanError(message.slice(stage.length + 2))}`;
    }
    const detection = /^Could not detect upstream protocol \(([\s\S]*)\)$/.exec(message);
    if (detection) return `暂未识别原代理协议（${detection[1].split('; ').map(humanError).join('；')}）`;
    return message
      .replace(/^(HTTP|HTTPS|SOCKS5) protocol detection timed out$/, '$1 协议识别超时。')
      .replace(/^Upstream SOCKS5 connection rejected \(([^)]+)\)$/, '上游 SOCKS5 连接被拒绝（响应码 $1）。')
      .replace(/^Upstream HTTP CONNECT rejected \(([^)]+)\)$/, '上游 HTTP CONNECT 被拒绝（$1）。')
      .replace(/^Subscription returned HTTP (\d+)$/, '订阅下载失败（HTTP $1）。')
      .replace(/^Check endpoint returned (.+)$/, '检测地址返回了非成功响应：$1')
      .replace(/^connect ECONNREFUSED (.+)$/, '连接被拒绝，请检查节点地址与端口：$1')
      .replace(/^connect ETIMEDOUT (.+)$/, '连接超时：$1')
      .replace(/^getaddrinfo ENOTFOUND (.+)$/, '无法解析服务器地址：$1')
      .replace(/^Individual port limit for this account is (\d+); use the shared entrance or release an idle port$/, '这个账户最多保留 $1 个独立端口。可以使用共享入口，或释放不再需要的独立端口。')
      .replace(/^Platform individual port limit is (\d+); use the shared entrance or release an idle port$/, '全平台最多保留 $1 个独立端口。可以继续使用共享入口，或联系管理员处理。')
      .replace(/^Reserved individual port (\d+) could not be bound(.*); the original reservation is retained$/, '独立端口 $1 无法监听$2。原端口预约保留，不自动换号；共享入口仍可使用。')
      .replace(/^No free proxy port in (\d+)-(\d+); excluded, reserved and occupied ports are unavailable(.*)$/, '独立端口池 $1–$2 暂无可用端口$3，避让、预约和已占用端口已跳过。共享入口仍可使用。')
      .replace(/^No free proxy port in (\d+)-(\d+)(.*)$/, '独立端口池 $1–$2 暂无可用端口$3。共享入口仍可使用。')
      .replace(/^Invalid individualPortIdleMinutes: expected 1-(\d+)\.$/, '空闲回收时间需要填写 1–$1 分钟的整数。')
      .replace(/^Invalid individualPortLimitPerUser: expected 1-(\d+)\.$/, '每个用户独立端口上限需要填写 1–$1 的整数。')
      .replace(/^Invalid individualPortTotalLimit: expected 1-(\d+)\.$/, '全平台独立端口上限需要填写 1–$1 的整数。');
  }

  function flowArt(className = '') {
    return `<svg class="${className}" viewBox="0 0 350 260" fill="none" aria-hidden="true"><defs><linearGradient id="cube" x1="110" y1="68" x2="240" y2="210" gradientUnits="userSpaceOnUse"><stop stop-color="#fff"/><stop offset="1" stop-color="#e1dcfb"/></linearGradient><linearGradient id="orb" x1="110" y1="68" x2="250" y2="210"><stop stop-color="#cfc1ed"/><stop offset="1" stop-color="#a5b5e5"/></linearGradient></defs><ellipse cx="183" cy="229" rx="92" ry="13" fill="#d6cceb" opacity=".35"/><circle cx="180" cy="130" r="89" stroke="#d9ceed" stroke-dasharray="3 7"/><ellipse cx="180" cy="130" rx="133" ry="42" transform="rotate(-25 180 130)" stroke="#d6cbed"/><circle cx="291" cy="76" r="8" fill="#c4b6e7"/><circle cx="60" cy="179" r="6" fill="#adbce5"/><circle cx="246" cy="224" r="4" fill="#d1bde4"/><path d="m181 55 67 39v79l-67 39-68-39V94Z" fill="url(#cube)" stroke="#dbd2f0" stroke-width="1.5"/><path d="m181 55 67 39-67 39-68-39Z" fill="#fff" opacity=".85"/><path d="m181 133 67-39v79l-67 39Z" fill="#d9d3f3"/><path d="M181 133v79" stroke="#c9bfe8"/><path d="m135 132 24 14m-24 11 24 14m-24 10 24 14" stroke="#cabde6" stroke-width="6" stroke-linecap="round"/><circle cx="233" cy="135" r="3" fill="#a59bd4"/><circle cx="233" cy="150" r="3" fill="#a59bd4"/><rect x="220" y="174" width="39" height="38" rx="12" fill="#fff" stroke="#e1d9ef" transform="rotate(-10 220 174)"/><path d="m231 189 6 5 9-12" stroke="#a494c6" stroke-width="2.5" stroke-linecap="round"/><rect x="67" y="58" width="43" height="43" rx="13" fill="#fff" stroke="#e3dbee" transform="rotate(12 67 58)"/><path d="M81 76v11m5-14v14m5-8v8" stroke="#a59bcc" stroke-width="2.5" stroke-linecap="round"/><path d="m283 173 2 5 5 2-5 2-2 5-2-5-5-2 5-2Z" fill="#c7b5e5"/><path d="m124 26 1.5 4 4 1.5-4 1.5-1.5 4-1.5-4-4-1.5 4-1.5Z" fill="#d1c2e9"/></svg>`;
  }

  async function api(path, options = {}) {
    const actorId = state.user?.id;
    const version = workspaceVersion;
    // A stalled request must not hold a batch slot forever, so every call
    // carries its own deadline and is aborted when it expires.
    const timeoutMs = options.timeoutMs ?? 40000;
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    // A caller may bring its own signal, so that a cancelled batch stops the
    // requests it started instead of leaving them running.
    const outer = options.signal;
    if (outer) {
      if (outer.aborted) controller.abort();
      else outer.addEventListener('abort', () => controller.abort(), {once: true});
    }
    let response;
    try {
      const {signal, ...rest} = options;
      response = await fetch(`/api${path}`, {credentials: 'same-origin', ...rest, signal: controller.signal, headers: {...(options.body ? {'Content-Type': 'application/json'} : {}), ...options.headers}, body: options.body ? JSON.stringify(options.body) : undefined});
    } catch (error) {
      clearTimeout(timer);
      if (error?.name === 'AbortError') {
        // A cancelled batch is not a failure: the caller drops the result.
        if (outer?.aborted) {
          const cancelledError = new Error('请求已取消。');
          cancelledError.cancelled = true;
          throw cancelledError;
        }
        const timeoutError = new Error('请求超时，服务器可能正在处理较慢的检测，请稍后重试。');
        timeoutError.status = 504;
        timeoutError.timeout = true;
        throw timeoutError;
      }
      throw new Error('网络请求失败，请检查网络连接后重试。');
    }
    clearTimeout(timer);
    let data;
    try { data = await response.json(); } catch { throw new Error('服务返回了无法读取的响应，请稍后重试。'); }
    if (!response.ok) {
      const error = new Error(humanError(data.error || `请求失败 (${response.status})`));
      error.status = response.status;
      error.activationApplied = Boolean(data.activationApplied);
      if (response.status === 401 && actorId && state.user?.id === actorId && version === workspaceVersion) {
        resetWorkspaceSession(); modalBusy(false); closeModal(); renderAuth();
        document.querySelector('#auth-error').innerHTML=`<div class="auth-error" role="alert">${esc(error.message)}</div>`;
      }
      throw error;
    }
    if (Array.isArray(data.items)) data.items.forEach(item => { if (item.lastError) item.lastError = humanError(item.lastError); if (item.portError) item.portError = humanError(item.portError); });
    if (data.proxy?.lastError) data.proxy.lastError = humanError(data.proxy.lastError);
    if (data.proxy?.portError) data.proxy.portError = humanError(data.proxy.portError);
    if (data.core?.lastError) data.core.lastError = humanError(data.core.lastError);
    return data;
  }

  function resetWorkspaceSession() {
    stopBatchChecks(false); workspaceVersion++; activeBatchCheck = null;
    state.user=null; state.loadId++; state.busy=false;
    // The busy mark of a modal is cleared as well, so that a modal that was
    // left busy can be closed after the session was reset.
    modalRoot.dataset.busy = '';
    [state.selected,state.bridgeSelected,state.serverSelected,state.userSelected,state.bridgeChecking].forEach(selection=>selection.clear());
    Object.assign(state,{proxies:[],users:[],bridges:[],subscriptions:[],serverNodes:[],serverStatus:{},settings:{},core:{},relay:{},dashboard:{},adminStatus:{},actual:{},scope:'own',search:'',filter:'all',pageIndex:1,bridgePageIndex:1,bridgeSearch:'',bridgeSubscription:'all',bridgeFilter:'all',bridgeMatchedSources:[],subscriptionSearch:'',subscriptionMatches:null,serverSearch:'',serverFilter:'all',serverPageIndex:1,userPageIndex:1,bridgeCheckProgress:null,proxyCheckProgress:null});
    state.invitations=[]; state.invitationPageIndex=1; state.invitationSearch=''; invitationVersion++;
    bridgeSearchVersion++; sourceSearchVersion++; serverDetectionVersion++; serverExportVersion++;
    [searchTimer,bridgeSearchTimer,sourceSearchTimer,serverSearchTimer].forEach(timer=>clearTimeout(timer));
  }

  function requireBatchAccount(actorId) {
    if (!actorId || state.user?.id !== actorId) throw new Error('登录账户已变更，批量操作已停止。');
  }

  function stopBatchChecks(render = true) {
    const run = activeBatchCheck;
    if (run) {
      run.cancelled = true;
      clearTimeout(run.renderTimer);
      // Abort the requests the batch started, so that a stopped check does not
      // keep the connections — and the server-side work — alive.
      run.controller?.abort();
      activeBatchCheck = null;
    }
    // The progress of the batch is cleared here as well, because the batch
    // may already be gone when it is stopped: the finish step then skips its
    // own cleanup, and the interface would stay in the "detecting" state.
    state.busy = false;
    state.proxyCheckProgress = null;
    state.bridgeCheckProgress = null;
    state.bridgeChecking.clear();
    if (render && state.user) renderPage();
  }

  const ownsBatchCheck = run => activeBatchCheck === run && state.user?.id === run.actorId && workspaceVersion === run.version;
  const runningBatchCheck = run => ownsBatchCheck(run) && !run.cancelled;

  function renderCheckPage(run) {
    if (!ownsBatchCheck(run) || state.page !== run.kind) return;
    if (run.kind === 'bridges') return renderBridgePage();
    const focused = document.activeElement;
    const id = focused?.id;
    const start = focused?.selectionStart;
    const end = focused?.selectionEnd;
    renderPage();
    const field = id && document.getElementById(id);
    if (field) {
      field.focus();
      try { if (start != null) field.setSelectionRange(start, end); } catch {}
    }
  }

  function scheduleCheckRender(run) {
    if (!runningBatchCheck(run) || run.renderTimer) return;
    run.renderTimer = setTimeout(() => { run.renderTimer = null; renderCheckPage(run); }, 80);
  }

  function startBatchCheck(kind, ids) {
    const run = {kind, ids, actorId: state.user.id, version: workspaceVersion, done: 0, total: ids.length, cancelled: false, requestErrors: [], renderTimer: null, controller: new AbortController()};
    activeBatchCheck = run;
    state.busy = true;
    if (kind === 'bridges') {
      state.bridgeCheckProgress = run;
      state.bridgeChecking = new Set(ids);
    } else state.proxyCheckProgress = run;
    const records = kind === 'bridges' ? state.bridges : state.proxies;
    const selected = new Set(ids);
    records.forEach(record => { if (selected.has(record.id)) delete record.checkRequestError; });
    renderCheckPage(run);
    return run;
  }

  async function checkPool(run, concurrency, request, applyResult) {
    let next = 0;
    const worker = async () => {
      while (runningBatchCheck(run) && next < run.ids.length) {
        const id = run.ids[next++];
        try {
          const result = await request(id, run.controller?.signal);
          if (!runningBatchCheck(run)) return;
          const item = (result.items || [result.item]).find(item => item?.id === id);
          if (!item) throw new Error('检测服务未返回这条记录的结果，请重试。');
          applyResult(id, item);
        } catch (error) {
          if (!runningBatchCheck(run)) return;
          // A request that was aborted on purpose is not a failure of the
          // proxy, so it is not reported as one.
          if (error?.cancelled) return;
          run.requestErrors.push(error.message);
          const records = run.kind === 'bridges' ? state.bridges : state.proxies;
          const record = records.find(item => item.id === id);
          if (record) record.checkRequestError = error.message;
          if (error.status === 401 || error.status === 403) run.cancelled = true;
        }
        run.done++;
        if (run.kind === 'bridges') state.bridgeChecking.delete(id);
        scheduleCheckRender(run);
      }
    };
    // A slow item occupies only its own slot; each free worker starts the next ID.
    await Promise.all(Array.from({length: Math.min(concurrency, run.ids.length)}, worker));
  }

  function finishBatchCheck(run) {
    clearTimeout(run.renderTimer);
    if (!ownsBatchCheck(run)) return;
    state.busy = false;
    state.proxyCheckProgress = null;
    state.bridgeCheckProgress = null;
    state.bridgeChecking.clear();
    renderCheckPage(run);
    activeBatchCheck = null;
  }

  function toast(message, error = false) {
    const element = document.createElement('div');
    element.className = `toast${error ? ' error' : ''}`;
    element.innerHTML = `${icon(error ? 'alert' : 'check')}<span>${esc(message)}</span>`;
    document.querySelector('#toast-region').append(element);
    setTimeout(() => element.remove(), error ? 7500 : 4200);
  }

  async function clipboard(text, message = '已复制完整代理入口') {
    try {
      if (navigator.clipboard && window.isSecureContext) { await navigator.clipboard.writeText(text); }
      else {
        const field = document.createElement('textarea');
        field.value = text; field.style.position = 'fixed'; field.style.opacity = '0';
        document.body.append(field); field.select();
        const copied = document.execCommand('copy'); field.remove();
        if (!copied) throw new Error('浏览器未允许复制，请在导出窗口中手动选择文本。');
      }
      toast(message);
    } catch (error) { toast(error.message || '复制失败，请在导出窗口中手动复制。', true); }
  }

  function renderAuth() {
    const setup = state.setupRequired;
    const register = !setup && state.authMode === 'register';
    document.title = `${setup ? '初始化' : register ? '注册' : '登录'} · 织路 WeaveRoute`;
    app.innerHTML = `<div class="auth-page"><header class="auth-header">${brand()}<span>每一条代理，都有自己的入口。</span></header><main class="auth-main"><section class="auth-story"><div class="eyebrow">WEAVE MANY INTO ONE</div><h1>连接世界，<br><span>从这里开始。</span></h1><p>把代理交给织路。<br>导入、连接、复制，在一个工作台轻松完成。</p>${flowArt('auth-art')}<div class="auth-features"><span>${icon('shield')}独立账户</span><span>${icon('globe')}境外中转</span><span>${icon('bolt')}便捷接入</span></div></section><section class="auth-card"><div class="eyebrow">${setup ? 'WELCOME TO WEAVE' : 'YOUR WORKSPACE'}</div><h2>${setup ? '创建你的工作台' : register ? '开启新的连接' : '欢迎回来'}</h2><p>${setup ? '只需创建管理员账户，即可开始配置和使用。' : register ? '创建账户，开始管理你的代理。' : '登录账户，继续管理你的代理与连接。'}</p><form id="auth-form"><div id="auth-error"></div>${setup || register ? '<div class="form-field"><label for="auth-name">你的称呼</label><input id="auth-name" name="name" placeholder="怎么称呼你？" autocomplete="name" required maxlength="80"></div>' : ''}<div class="form-field"><label for="auth-email">邮箱地址</label><input id="auth-email" name="email" type="email" placeholder="you@example.com" autocomplete="email" required maxlength="254"></div><div class="form-field"><label for="auth-password">${setup || register ? '设置密码' : '登录密码'}</label><div class="password-wrap"><input id="auth-password" name="password" type="password" placeholder="${setup || register ? '至少 8 个字符' : '请输入密码'}" autocomplete="${setup || register ? 'new-password' : 'current-password'}" required ${setup || register ? 'minlength="8"' : ''} maxlength="256">${iconBtn('显示或隐藏密码','toggle-password','eye')}</div></div>${btn(`${setup ? '创建管理员并进入' : register ? '创建账户' : '登录工作台'} ${icon('arrow')}`, 'submit-auth', 'primary auth-submit')}<div class="auth-switch">${setup ? '这是首次初始化，管理员和用户共用这一登录入口。' : register ? '已经有账户？<button type="button" class="text-btn" data-action="auth-login">直接登录</button>' : state.registrationEnabled ? '还没有账户？<button type="button" class="text-btn" data-action="auth-register">创建账户</button>' : '注册暂未开放，请联系管理员。'}</div></form></section></main><footer class="auth-footer">织路 WeaveRoute · 让连接更简单</footer></div>`;
    document.querySelector('[data-action="submit-auth"]').type = 'submit';
    if (document.querySelector('#auth-name')) document.querySelector('#auth-name').maxLength = 60;
    document.querySelector('#auth-password').maxLength = 128;
    if (!setup) document.querySelector('[data-action="submit-auth"]').insertAdjacentHTML('beforebegin', `<div class="form-field"><label for="auth-invitation">${register ? '激活码' : '激活码（激活或续期时填写）'}</label><div class="password-wrap"><input id="auth-invitation" name="invitationCode" type="password" placeholder="${register ? '请输入管理员提供的激活码' : '账户有效时可留空'}" autocomplete="off" maxlength="128" ${register ? 'required' : ''}>${iconBtn('显示或隐藏激活码','toggle-invitation','eye')}</div><span class="help">${register ? '使用后开始计时，每个激活码只能使用一次。' : '首次激活或到期后填写新码，原账户数据保留；管理员无需填写。'}</span></div>`);
  }

  const pageLabels = {overview:'工作台', proxies:'我的代理', users:'用户管理', bridges:'中转节点', settings:'系统设置', servers:'服务器节点', account:'账户信息'};
  function renderShell() {
    document.title = `${pageLabels[state.page]} · 织路 WeaveRoute`;
    const nav = (page, label, glyph) => `<a class="nav-item ${state.page === page ? 'active' : ''}" href="#${page}" ${state.page === page ? 'aria-current="page"' : ''}>${icon(glyph)}<span>${label}</span></a>`;
    app.innerHTML = `<div class="shell"><div class="sidebar-overlay" data-action="close-menu"></div><aside class="sidebar">${brand()}<nav aria-label="主导航"><div class="nav-group">工作区</div>${nav('overview','工作台','grid')}${nav('proxies',admin() ? '代理管理' : '我的代理','proxy')}${admin() ? `<div class="nav-group">管理</div>${nav('users','用户管理','users')}${nav('bridges','中转节点','globe')}${nav('settings','系统设置','settings')}` : ''}<div class="nav-group">个人</div>${nav('account','账户信息','user')}</nav><div class="sidebar-bottom"><div class="sidebar-note">${icon('globe')}<strong>多条路径，织成一条</strong>每条代理独立映射。<br>导入后即可复制入口使用。</div><div class="sidebar-footer"><span>WEAVE ROUTE</span><span>v0.1</span></div></div></aside><div class="workspace"><header class="topbar"><div class="breadcrumb">${iconBtn('打开导航','menu','menu','', 'menu-toggle')}<span>织路</span>${icon('chevron')}<span id="breadcrumb-label">${pageLabels[state.page]}</span></div><div class="topbar-right"><span class="mode-pill">${admin() ? '管理员工作台' : '用户工作台'}</span><button type="button" class="user-chip" data-action="account"><span class="avatar">${esc((state.user.name || 'U').slice(0,1).toUpperCase())}</span><span>${esc(state.user.name)}</span>${icon('down')}</button>${iconBtn('退出登录','logout','logout')}</div></header><main class="content" id="page-content"></main></div></div>`;
    if (admin()) app.querySelector('.nav-item[href="#settings"]').insertAdjacentHTML('afterend', nav('servers','服务器节点','proxy'));
  }

  function heading(title, description, actions = '') {
    return `<div class="page-heading"><div><div class="eyebrow">${admin() && ['users','bridges','settings','servers'].includes(state.page) ? '管理' : '工作区'}</div><h1>${title}</h1><p>${description}</p></div>${actions ? `<div class="actions">${actions}</div>` : ''}</div>`;
  }

  /* ---------- 页面内操作说明条 ----------
   * 目的是让人不用问"这个按钮是干什么的、该先点哪个"。
   * 每一节说明三件事：这一节的按钮分别是什么作用、它们的先后顺序、
   * 以及某个操作会给下一步带来什么影响。 */
  const guideTags = {need: ['need','必需'], optional: ['optional','可选'], careful: ['careful','注意']};
  function guideRow(op, text, rel, tag) {
    const tagHtml = tag ? `<span class="guide-tag ${tag}">${guideTags[tag][1]}</span>` : '';
    return `<div class="guide-row"><div class="guide-row-name"><span class="guide-op">${op}</span>${tagHtml}</div><div class="guide-row-body">${text}${rel ? `<span class="guide-rel">${rel}</span>` : ''}</div></div>`;
  }
  function guideFlow(steps, note) {
    const parts = steps.map((s,i) => `<span class="guide-flow-step">${i ? '' : ''}<b>${i+1}</b> ${s}</span>`);
    const withArrows = parts.map((p,i) => i ? `<span class="guide-flow-arrow">→</span>${p}` : p).join('');
    return `<div class="guide-flow">${withArrows}${note ? `<span class="guide-flow-note">${note}</span>` : ''}</div>`;
  }
  function guide(page, data) {
    const rows = (data.rows || []).map(r => guideRow(r[0], r[1], r[2], r[3])).join('');
    return `<details class="guide"${data.open ? ' open' : ''}><summary><span class="guide-mark">${icon('info')}</span><span><span class="guide-title">${data.title}</span><span class="guide-sub">${data.sub}</span></span><span class="guide-caret">${icon('down')}</span></summary><div class="guide-body">${data.flow ? guideFlow(data.flow[0], data.flow[1]) : ''}<div class="guide-rows">${rows}</div>${data.note ? `<div class="guide-note"><strong>${data.noteTitle || '说明'}</strong>${data.note}</div>` : ''}</div></details>`;
  }
  /* ---------- 各面板的说明内容 ----------
   * 每一条对应页面上真实存在的按钮，写清楚"做什么 / 前置条件 / 影响什么"。 */
  const guideContent = {
    overview: {
      title: '这一节是做什么的',
      sub: '工作台 · 全局概览',
      open: true,
      flow: [['导入原代理', '检测完整链路', '复制入口使用'], '顺序不能跳：没检测过的代理状态是「待检测」，复制出来的入口也不保证可用。'],
      rows: [
        ['导入我的代理', '把原代理登记进工作台。每条原代理会生成<b>属于你自己的接入凭据</b>，别人拿到你的凭据也只会走到你自己的那条代理。', '这是唯一的入口，没有它后面两步都无从谈起。', 'need'],
        ['刷新', '重新读取服务端当前的代理数、可用数、连接数和流量。', '只是重新显示，不会改变任何配置。', 'optional'],
        ['查看全部', '跳到代理列表页做导入、检测、复制等操作。', '工作台只做概览，真正干活在那一页。', 'optional'],
      ],
      noteTitle: '看状态先看这几个数',
      note: '<ul><li><b>可用代理</b>：完整链路检测通过的数量，只有这些复制出来的入口才真正能用。</li><li><b>当前连接</b>：此刻正有流量经过的连接数，用来判断入口是否还在工作。</li><li><b>累计流量</b>：经网关传输的实际字节数，一直不涨说明入口没有真正被使用。</li></ul>',
    },
    proxies: {
      title: '这一节是做什么的',
      sub: '代理管理 · 导入、检测、复制入口',
      open: false,
      flow: [['导入代理', '检测', '复制配置'], '检测可以只做单条，也可以勾选多条批量检测；批量检测期间其他操作会被暂时禁用。'],
      rows: [
        ['导入代理', '粘贴原代理列表或上传文件，每行一条，支持 <b>host:port</b>、<code>http://host:port</code>、<code>socks5://user:pass@host:port</code>。', '导入后立刻会给你生成接入凭据，但状态是「待检测」——导入成功不等于能用。', 'need'],
        ['检测完整链路', '真正把流量走一遍：工作台 → 中转 → 原代理 → 目标站，回填真实出口 IP 和耗时。', '这是判断"能不能用"的唯一依据。失败时看提示里的具体原因。', 'need'],
        ['批量导出', '把当前筛选结果导成一个文件，格式可选 Clash / V2Ray / 通用链接。', '导出的内容就是最终给客户端用的配置，导出前请确认这些条状态是「可用」。', 'need'],
        ['复制完整代理配置', '复制这一条代理的接入地址、端口、用户名和密码。', '共享入口的所有代理共用同一个地址端口，靠<b>用户名密码区分</b>，所以凭据不能给错人。', 'need'],
        ['端口设置', '为这条代理申请一个<b>独立端口</b>。只有当你的客户端不支持"同端口不同账号"时才需要。', '独立端口会占用端口资源，空闲一段时间后可以自动回收；共享入口始终可用。', 'optional'],
        ['启用 / 停用（单条）', '临时关掉某条代理的接入，配置和数据都保留。', '停用后用这条凭据连上来会直接被拒，共享入口不受影响。', 'optional'],
        ['删除', '移除这条代理记录，连同它的接入凭据一起作废。', '<b>删除后凭据不可恢复</b>，之前复制给别人的配置会失效。', 'careful'],
        ['全选当前筛选结果', '把当前筛选出来的全部代理勾上，配合批量检测或批量导出。', '跨页选择也会被计入，注意「已选 N 条」提示。', 'optional'],
        ['停止检测', '中途取消正在进行的批量检测。', '取消后已经出结果的条目保留结果，没出结果的保持「待检测」。', 'optional'],
      ],
      noteTitle: '状态怎么读',
      note: '<ul><li><b>待检测</b>：刚导入，还没验证过。</li><li><b>可用</b>：链路走通，能直接用。</li><li><b>检测失败</b>：看失败原因——凭据错误、原代理不通、或者中转节点没配。</li><li><b>已停用</b>：被人为关掉，不是故障，重新启用即可。</li></ul>',
    },
    users: {
      title: '这一节是做什么的',
      sub: '用户管理 · 账户、权限与有效期',
      open: false,
      flow: [['创建激活码', '把码发给对方', '对方注册并激活'], '激活码一次只能用一次，用掉后自动从列表移除。'],
      rows: [
        ['创建激活码', '生成一批带有效期的激活码，可以指定每个码的可用时长或设为永久。', '码是对方注册的前提，也是你控制"这个账号能用多久"的唯一手段。', 'need'],
        ['导入订阅', '为这个账户补充使用时长。', '未到期的账户叠加时长，已到期的从补充时刻重新算。', 'optional'],
        ['调整权限', '在普通用户和管理员之间切换，或直接停用账户。', '系统<b>不允许停用或降级最后一个管理员</b>，否则所有人都进不了管理面板。', 'careful'],
        ['删除账户', '移除该账户及其全部代理。', '不可撤销，该账户名下的所有代理配置一起消失。', 'careful'],
        ['补充时长', '给普通用户续期，需要一个未使用的激活码。', '管理员账户本身不受有效期限制，这个按钮只对普通用户出现。', 'optional'],
      ],
      noteTitle: '账户的三种状态',
      note: '<ul><li><b>已启用</b>：能登录、能用代理。</li><li><b>未激活</b>：注册了但没填激活码，只能登录看界面，不能用代理。</li><li><b>已到期</b>：时长用完，代理入口会拒绝连接，重新填码即可恢复，原数据不丢。</li></ul>',
    },
    servers: {
      title: '这一节是做什么的',
      sub: '服务器节点 · 对外提供转发入口的机器',
      open: false,
      flow: [['创建服务器节点', '填公网地址与端口', '部署说明 → 放到你自己的服务器'], '节点是"你的服务器"在平台上的登记项；真正的转发程序要你自己部署上去。'],
      rows: [
        ['创建服务器节点', '登记一台对外提供代理服务的机器：公网 IPv4/IPv6、监听端口、接入用户名密码、Shadowsocks 端口。', '端口留空会自动分配一个；接入凭据留空也会自动生成。', 'need'],
        ['重新识别', '自动探测本机的公网地址，填进 IPv4 / IPv6 输入框。', '在云服务器上用它最省事；探测不到就手填。', 'optional'],
        ['部署说明', '给出把转发程序部署到这台机器的具体命令和配置片段。', '拿到这份说明才能真正对外提供服务，登记本身不会替你装任何东西。', 'need'],
        ['复制配置', '复制该节点的完整接入配置（地址、端口、账号密码）。', '这份配置就是给客户端用的，请只发给需要的人。', 'need'],
        ['编辑服务器节点', '修改已登记节点的地址、端口或凭据。', '改动后旧凭据立即失效，正在用旧配置的客户端会连不上。', 'optional'],
        ['启用所选 / 停用所选', '批量开关节点。两个按钮分别控制勾选项的启用与停用。', '停用后该节点不再接受接入，配置保留。', 'optional'],
        ['删除所选', '移除节点登记。', '已经部署在服务器上的程序不会因此停止，需要你自己去服务器上停。', 'careful'],
      ],
      noteTitle: '节点和工作台是什么关系',
      note: '<ul><li><b>工作台</b>：管理入口，登记代理、跑检测、发凭据。</li><li><b>服务器节点</b>：真正承载转发流量的机器，由你部署和维护。</li><li>两者独立：工作台里删掉节点，不会影响你服务器上已经在跑的进程。</li></ul>',
    },
    bridges: {
      title: '这一节是做什么的',
      sub: '中转节点 · 境外出口的挑选与切换',
      open: false,
      flow: [['添加节点 / 导入订阅', '检测节点', '加入优选', '在系统设置里选方式'], '测速默认只测节点自身；要验证"节点+原代理"的组合，要选「完整链路」。'],
      rows: [
        ['添加节点', '手工填一个境外 HTTP / HTTPS / SOCKS5 节点。', '节点应当位于香港等境外地区。', 'need'],
        ['导入订阅', '从一个订阅地址批量拉取节点。', '订阅地址失效时这里会拉不到内容，需要重新获取。', 'need'],
        ['立即检测', '对候选节点测速，评估延迟与可用性。', '<b>默认只检测节点自身</b>，与原代理是否可用无关；切到「完整链路」才测组合。', 'need'],
        ['加入优选 / 移出优选', '把节点放进或移出自动优选候选池。表格里选中一行后出现这两个按钮。', '只有优选池里的节点才会被自动优选模式选中。', 'need'],
        ['删除所选', '移除节点记录。', '若该节点正被优选模式使用，需先在系统设置里换掉它。', 'careful'],
        ['管理订阅', '查看和维护已有的订阅地址。', '订阅失效会导致节点批量消失，建议先检测再依赖。', 'optional'],
        ['选香港候选', '从检测结果里挑出香港节点作为优选。', '是"选香港"这一快捷筛选，不是最终启用——还要加入优选并保存设置。', 'optional'],
      ],
      noteTitle: '三种中转方式怎么选',
      note: '<ul><li><b>服务器直连</b>：当前服务器直接连原代理，不走额外中转。最简单，但原代理必须允许你的服务器 IP 直连。</li><li><b>固定节点</b>：所有新连接都走指定的那一个节点。可控，但该节点挂了新连接就全断。</li><li><b>自动优选</b>：新连接失败时自动换另一个候选节点重试，已建立的连接保持原路径不变。</li></ul>',
    },
    settings: {
      title: '这一节是做什么的',
      sub: '系统设置 · 入口地址、注册与转发核心',
      open: false,
      flow: [['填入口地址与端口', '保存设置', '放行防火墙', '重启或重载核心'], '保存后新建立的连接立即生效，已经建立的连接保持不变。'],
      rows: [
        ['开放用户注册', '允许新用户自助注册。', '关闭后已有用户照常登录，只是不能再注册新账户。', 'optional'],
        ['对外接入地址', '用户配置客户端时填的域名或 IP（不含协议和端口）。', '留空就自动用你访问工作台时的地址。', 'need'],
        ['代理监听地址', '转发服务绑定在哪个地址上。<b>公网部署必须填 0.0.0.0</b>，只填 127.0.0.1 外部连不上。', '改完记得放行对应端口的防火墙。', 'need'],
        ['共享代理端口', '所有代理共用的入口端口，靠凭据区分是哪一条。', '和独立端口不能重复。', 'need'],
        ['出口检测地址', '检测时用来查真实出口 IP 的地址。', '必须是完整的 http:// 或 https:// 地址，否则保存会被拒绝。', 'need'],
        ['中转方式', '决定新连接走不走中转、怎么走。', '三种方式的区别见「中转节点」那一节的说明。', 'need'],
        ['保存设置', '把上面的改动写入服务端。', '保存前会校验格式，填错会当场报错并指出是哪一项。', 'need'],
        ['刷新状态', '重新读取当前生效的配置和端口占用情况。', '只读，不改任何东西。', 'optional'],
      ],
      noteTitle: '端口回收规则',
      note: '<ul><li><b>可回收</b>：独立端口空闲超过设定时长后释放，代理数据和共享入口不受影响。</li><li><b>固定保留</b>：手动指定并固定下来的端口不参与回收。</li><li>正在承载活跃连接的端口不会被回收；调低上限也不会强行释放已有端口。</li></ul>',
    },
    account: {
      title: '这一节是做什么的',
      sub: '账户信息 · 个人资料与密码',
      open: false,
      rows: [
        ['补充时长', '给当前账户续期，需要一个管理员给的未使用激活码。', '管理员账户本身永久有效，不显示这个按钮。', 'optional'],
        ['更新密码', '修改登录密码，保存后其他设备需要重新登录。', '当前密码填错会当场提示，不会改动。', 'need'],
        ['退出当前账户', '退出登录，回到登录页。', '只影响当前会话，不影响代理配置。', 'optional'],
      ],
      noteTitle: '这里放什么',
      note: '<ul><li><b>个人资料</b>：显示你的账户名、角色和创建时间，这些由管理员创建账户时确定，不能在此修改。</li><li><b>接入提示</b>：说明每条转发代理用的是独立凭据，凭据丢了可以在代理列表里重新签发。</li></ul>',
    },
  };

  const footer = () => '<footer class="footer"><span>织路 WeaveRoute · 让每一条代理都有自己的入口</span><span>简单连接，安心使用。</span></footer>';
  function empty(title, detail, action = '', glyph = 'proxy') {
    return `<div class="empty"><div class="empty-symbol">${icon(glyph)}</div><h3>${title}</h3><p>${detail}</p>${action}</div>`;
  }
  function skeleton() {
    return `<div class="page-heading"><div><div class="skeleton" style="height:25px;width:150px"></div><div class="skeleton" style="height:12px;width:240px;margin-top:13px"></div></div></div><div class="stat-grid">${Array.from({length:4},()=>'<div class="stat"><div class="skeleton" style="height:15px;width:75px"></div><div class="skeleton" style="height:30px;width:95px;margin-top:22px"></div></div>').join('')}</div><div class="card loading-card">${Array.from({length:5},()=>'<div class="skeleton"></div>').join('')}</div>`;
  }

  async function loadPage(quiet = false) {
    if (!state.user) return;
    const loadId = ++state.loadId;
    const content = document.querySelector('#page-content');
    if (!content) return;
    if (!quiet) content.innerHTML = skeleton();
    try {
      if (state.page === 'overview') {
        const [dashboard, proxies] = await Promise.all([api('/dashboard'), api('/proxies')]);
        if (loadId !== state.loadId) return;
        state.dashboard = dashboard; state.proxies = proxies.items;
        if (admin()) {
          const [status, relay] = await Promise.all([api('/admin/status'), api('/admin/relay')]);
          if (loadId !== state.loadId) return;
          state.adminStatus = status; state.core = status.core || {}; state.relay = relay.relay;
        }
      } else if (state.page === 'proxies') {
        const [proxies, dashboard] = await Promise.all([api(`/proxies${state.scope === 'all' && admin() ? '?scope=all' : ''}`), api('/dashboard')]);
        if (loadId !== state.loadId) return;
        state.proxies = proxies.items; state.dashboard = dashboard;
        const availableIds = new Set(state.proxies.map(p => p.id));
        state.selected = new Set([...state.selected].filter(id => availableIds.has(id)));
      } else if (state.page === 'users') {
        const data = await api('/admin/users');
        if (loadId !== state.loadId) return;
        state.users = data.items;
        const available = new Set(state.users.filter(u => u.id !== state.user.id).map(u => u.id));
        state.userSelected = new Set([...state.userSelected].filter(id => available.has(id)));
      } else if (state.page === 'account') {
        const data = await api('/me');
        if (loadId !== state.loadId) return;
        state.user = data.user;
      } else if (state.page === 'servers') {
        const data = await api('/admin/server-nodes');
        if (loadId !== state.loadId) return;
        state.serverNodes = data.items; state.serverStatus = data.status || {};
        const available = new Set(state.serverNodes.map(node => node.id));
        state.serverSelected = new Set([...state.serverSelected].filter(id => available.has(id)));
      } else if (state.page === 'bridges' || state.page === 'settings') {
        const [bridges, settings, core, relay, subscriptions] = await Promise.all([api('/admin/bridges'), api('/admin/settings'), api('/admin/core'), api('/admin/relay'), api('/admin/subscriptions')]);
        if (loadId !== state.loadId) return;
        state.bridges = bridges.items; state.subscriptions = subscriptions.items; state.settings = settings.settings; state.actual = settings.actual || settings.settings.actual || {}; state.core = core.core; state.relay = relay.relay;
        const available = new Set(state.bridges.map(b => b.id));
        state.bridgeSelected = new Set([...state.bridgeSelected].filter(id => available.has(id)));
        if (!['all','manual','matched'].includes(state.bridgeSubscription) && !state.subscriptions.some(s => s.id === state.bridgeSubscription)) state.bridgeSubscription = 'all';
      }
      if (loadId === state.loadId && state.user) renderPage();
    } catch (error) {
      if (loadId !== state.loadId || !state.user) return;
      content.innerHTML = `${heading(pageLabels[state.page], '页面暂时无法加载。')}<div class="error-panel"><h2>连接遇到了一点问题</h2><p>${esc(error.message)}</p>${btn('重新加载','refresh','primary','refresh')}</div>${footer()}`;
    }
  }

  function renderPage() {
    const target = document.querySelector('#page-content');
    if (!target) return;
    const views = {overview: overviewView, proxies: proxiesView, users: usersView, bridges: bridgesView, settings: settingsView, servers: serversView, account: accountView};
    target.innerHTML = views[state.page]() + (admin() && state.page === 'overview' ? relayOverview() : '') + footer();
    target.querySelectorAll('input[name="password"],input[name="confirmPassword"]').forEach(input => { input.maxLength = 128; });
    if (state.page === 'bridges') {
      const quick=target.querySelector('#relay-mode-quick');
      if(quick){quick.insertAdjacentHTML('beforeend','<option value="direct">服务器直连</option>');quick.value=state.settings.relayMode||'manual';}
      const page = bridgePageItems();
      const count = page.filter(b => state.bridgeSelected.has(b.id)).length;
      const checkbox = target.querySelector('[data-action="select-bridge-page"]');
      if (checkbox) checkbox.indeterminate = count > 0 && count < page.length;
      const toolbar=target.querySelector('.bridge-selection-tools');
      if(toolbar)toolbar.insertAdjacentHTML('afterend',`<div class="node-scope-toolbar"><label for="bridge-check-scope">测速范围</label><select id="bridge-check-scope" aria-label="节点测速范围" ${state.busy?'disabled':''}><option value="node" ${state.bridgeCheckScope==='node'?'selected':''}>节点直连</option><option value="chain" ${state.bridgeCheckScope==='chain'?'selected':''}>完整链路</option></select><span>${state.bridgeCheckScope==='chain'?'通过节点连接原代理，检测完整转发链路。':'只检测节点自身，与原代理是否可用无关。'}</span></div>`);
      const note=target.querySelector('.bridge-footnote');if(note)note.textContent='默认测速只检测节点自身，与原代理无关。选择“完整链路”后检测节点与原代理的组合；组合检测失败不代表节点本身不可用。测速不改变优选范围。来源 IP 有白名单时，请固定使用已登记的出口。';
    }
    const workspace = state.page === 'proxies' ? {kind:'proxy',items:filteredProxies(),page:state.pageIndex,selection:state.selected} : state.page === 'servers' ? {kind:'server',items:filteredServerNodes(),page:state.serverPageIndex,selection:state.serverSelected} : state.page === 'users' ? {kind:'user',items:state.users,page:state.userPageIndex,selection:state.userSelected} : null;
    if (workspace) {
      const items = workspace.items.slice((workspace.page-1)*pageSize,workspace.page*pageSize).filter(item => workspace.kind !== 'user' || item.id !== state.user.id);
      const count = items.filter(item => workspace.selection.has(item.id)).length;
      target.querySelectorAll(`[data-action="select-${workspace.kind}-page"]${workspace.kind === 'proxy' ? ',[data-action="select-page"]' : ''}`).forEach(checkbox => {checkbox.indeterminate = count > 0 && count < items.length;});
    }
  }

  function stat(label, value, detail, glyph, color = '') {
    return `<div class="stat"><div class="stat-head"><span class="stat-label">${label}</span><div class="stat-icon ${color}">${icon(glyph)}</div></div><div class="stat-value">${esc(value)}</div><div class="stat-foot">${detail}</div></div>`;
  }
  function overviewView() {
    const d = state.dashboard;
    const s = state.adminStatus || {};
    return `${heading('工作台', '所有连接，尽在掌握。', btn('刷新','refresh','','refresh'))}${guide('overview', guideContent.overview)}<section class="welcome-card"><div class="welcome-copy"><div class="eyebrow">WELCOME TO WEAVE</div><h2>${esc(state.user.name)}，欢迎回来。</h2><p>把代理放进来，把入口带出去。<br>让每一次连接，都简单一点。</p>${btn('导入我的代理','import-proxies','primary','plus')}</div>${flowArt('welcome-art')}</section><div class="stat-grid">${stat(admin() ? '平台代理' : '我的代理',num(d.proxyCount),admin() ? '全平台已保存的代理映射' : '已保存的代理映射','proxy')}${stat('可用代理',num(d.readyCount),'完整链路检测通过','shield','green')}${stat('当前连接',num(d.activeConnections),'当前正在使用的连接','activity','blue')}${stat(admin() ? '全平台流量' : '累计流量',bytes(d.trafficBytes),'经网关传输的实际流量','traffic','orange')}</div><div class="overview-grid"><section class="card"><div class="card-header"><div><h2>三步，完成连接</h2><p>从原代理到可用入口，没有复杂的操作。</p></div>${icon('bolt')}</div><div class="steps"><div class="step"><div class="step-number">01</div><h3>导入原代理</h3><p>粘贴 HTTP 或 SOCKS5 代理，一次可以添加多条。</p></div><div class="step"><div class="step-number">02</div><h3>检查完整链路</h3><p>检测境外中转与原代理，查看真实连接结果。</p></div><div class="step"><div class="step-number">03</div><h3>复制入口使用</h3><p>复制或批量导出，在你的软件里直接配置。</p></div></div></section><section class="card"><div class="card-header"><h2>${admin() ? '平台概览' : '我的接入'}</h2>${icon(admin() ? 'cpu' : 'globe')}</div><div class="card-body">${admin() ? `<div class="info-line"><span>注册账户</span><strong>${num(Array.isArray(s.users) ? s.users.length : s.users ?? s.userCount)}</strong></div><div class="info-line"><span>平台代理</span><strong>${num(Array.isArray(s.proxies) ? s.proxies.length : s.proxies ?? s.proxyCount)}</strong></div><div class="info-line"><span>中转节点</span><strong>${num(Array.isArray(s.bridges) ? s.bridges.length : s.bridges ?? s.bridgeCount)}</strong></div><div class="info-line"><span>共享转发核心</span><span class="badge ${state.core.running ? 'success' : ''}">${state.core.running ? '运行中' : '未运行'}</span></div>` : `<div class="info-line"><span>接入地址</span><strong class="mono">${esc(d.publicHost || '由管理员配置')}</strong></div><div class="info-line"><span>共享端口</span><strong class="mono">${esc(d.sharedPort || '—')}</strong></div><div class="info-line"><span>认证方式</span><strong>每条代理独立凭据</strong></div><div class="info-line"><span>支持协议</span><strong>HTTP / SOCKS5</strong></div>`}</div></section></div><section class="card"><div class="card-header"><div><h2>我的最近代理</h2><p>入口配置会一直保留，随时可以回来复制。</p></div><a class="text-btn caption" href="#proxies">查看全部 ${icon('arrow')}</a></div>${state.proxies.length ? proxyTable(state.proxies.slice(0,5), false) : empty('从第一条代理开始','还没有添加代理。导入后，你可以在这里查看状态并复制入口。',btn('导入代理','import-proxies','soft','plus'))}</section>`;
  }

  function filteredProxies() {
    const q = state.search.toLowerCase();
    return state.proxies.filter(p => (!q || `${p.name} ${p.server} ${p.port} ${p.localPort} ${p.type} ${endpointModeLabel(p)}`.toLowerCase().includes(q)) && (state.filter === 'all' || state.filter === 'ready' && ready(p) || state.filter === 'error' && failed(p) || state.filter === 'disabled' && !p.enabled || state.filter === 'pending' && p.enabled && !ready(p) && !failed(p)));
  }
  function proxyTable(items, selectable = true) {
    const allSelected = items.length > 0 && items.every(p => state.selected.has(p.id));
    const host = state.dashboard.publicHost || window.location.hostname;
    const rows = items.map(p => {
      const checkCell = selectable ? `<td class="check-cell"><input type="checkbox" data-action="select-proxy" data-id="${esc(p.id)}" aria-label="选择 ${esc(p.name)}" ${state.selected.has(p.id) ? 'checked' : ''}></td>` : '<td class="check-cell mobile-only"></td>';
      const checkDetail = p.checkRequestError ? esc(p.checkRequestError) : failed(p) ? esc(p.lastError || '请重新检测') : p.latencyMs != null && ready(p) ? `${num(p.latencyMs)} ms · ${date(p.lastCheckedAt)}` : p.lastCheckedAt ? date(p.lastCheckedAt) : p.type === 'auto' ? '检测时识别代理协议' : '尚未进行链路检测';
      const mode = endpointMode(p);
      const sharedPort = state.dashboard.sharedPort || state.dashboard.proxySharedPort || state.settings?.proxySharedPort;
      const sharedAddress = sharedPort ? `${esc(host)}:${esc(sharedPort)}` : '共享入口配置中';
      const individualAddress = p.localPort ? `${esc(host)}:${esc(p.localPort)}` : '';
      const conflicted = portConflict(p);
      const individualCopy = p.localPort ? iconBtn(conflicted ? '独立端口冲突，暂不可复制' : '复制独立端口配置','copy-individual','copy',p.id,'',conflicted ? 'disabled' : '') : '';
      const individualHint = conflicted ? '原预约保留，共享入口仍可用' : mode === 'leased' ? `最近使用 ${date(p.portLastUsedAt || p.portAllocatedAt)}` : '固定保留，不自动回收';
      return `<tr data-proxy-id="${esc(p.id)}">${checkCell}
        <td class="proxy-main"><div class="proxy-name"><div class="proxy-symbol">${icon('proxy')}</div><div><div class="proxy-title" title="${esc(p.name)}">${esc(p.name || '未命名代理')}</div><div class="proxy-sub"><span>${esc(protocolLabel(p.type))}</span> · ${p.exitIp ? `出口 ${esc(p.exitIp)}` : fullDate(p.createdAt)}</div></div></div></td>
        <td class="proxy-upstream"><span class="mono nowrap muted">${esc(p.server)}:${esc(p.port)}</span>${p.username ? `<div class="proxy-sub">${icon('lock')}已配置上游认证</div>` : ''}</td>
        <td class="proxy-status">${statusBadge(p)}<div class="caption" title="${esc(p.checkRequestError || p.lastError || '')}" style="margin-top:5px;max-width:135px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${checkDetail}</div></td>
        <td class="proxy-endpoint"><div class="endpoint" title="每条凭据独立路由${p.enabled ? '' : '；恢复后使用原入口'}"><span class="badge blue">共享</span><span class="mono">${sharedAddress}</span>${iconBtn('复制完整代理配置','copy-proxy','copy',p.id)}</div>${individualAddress ? `<div class="endpoint endpoint-secondary ${conflicted ? 'endpoint-conflicted' : ''}" title="${esc(individualHint)}"><span class="badge ${conflicted ? 'error' : endpointModeClass(p)}">${conflicted ? '冲突' : mode === 'leased' ? '独立' : '固定'}</span><span class="mono">${individualAddress}</span>${individualCopy}</div>` : p.portError ? '<div class="proxy-sub"><span class="badge pending">独立端口申请失败</span></div>' : ''}</td>
        ${state.scope === 'all' && selectable ? `<td class="proxy-owner"><span class="caption">${esc(p.userName || p.userEmail || p.userId)}</span></td>` : ''}
        <td class="proxy-actions"><div class="row-actions">${iconBtn('检测完整链路','check-proxy','activity',p.id)}${iconBtn('端口设置','proxy-port','settings',p.id)}${iconBtn('更多代理操作','proxy-more','menu',p.id)}</div></td>
      </tr>`;
    }).join('');
    return `<div class="table-wrap mobile-cards proxy-table"><table><thead><tr>${selectable ? `<th class="check-cell"><input type="checkbox" data-action="select-page" aria-label="选择当前页全部代理" ${allSelected ? 'checked' : ''}></th>` : ''}<th>代理名称</th><th>原代理</th><th>状态</th><th>转发入口</th>${state.scope === 'all' && selectable ? '<th>所属账户</th>' : ''}<th style="text-align:right">操作</th></tr></thead><tbody>${rows}</tbody></table></div>`;
  }

  function workspaceSelection(kind, items, filtered, selection, page, pages, unit) {
    const hidden = selection.size - filtered.filter(item => selection.has(item.id)).length;
    const previous = kind === 'proxy' ? 'previous-page' : `previous-${kind}-page`;
    const next = kind === 'proxy' ? 'next-page' : `next-${kind}-page`;
    const selectLabel = kind === 'proxy' ? '全选当前筛选结果' : '全选筛选结果';
    const selectTitle = kind === 'proxy' ? '只保留当前筛选结果，取消之前已选的代理' : '';
    return `<div class="bridge-selection-tools workspace-selection" data-workspace="${kind}"><label class="page-select"><input type="checkbox" data-action="select-${kind}-page" aria-label="选择本页所有${unit}" ${items.length && items.every(item => selection.has(item.id)) ? 'checked' : ''} ${!items.length || state.busy ? 'disabled' : ''}><span>选择本页</span></label><button type="button" class="text-btn" data-action="select-filtered-${kind}" title="${selectTitle}" ${!filtered.length || state.busy ? 'disabled' : ''}>${selectLabel}（${num(filtered.length)}）</button><span class="bridge-total">${selection.size ? `已选 ${num(selection.size)} ${unit === '账户' ? '个' : '条'}${hidden ? ` · ${num(hidden)} ${unit === '账户' ? '个' : '条'}在其他筛选中` : ''}` : `共 ${num(filtered.length)} ${unit === '账户' ? '个账户' : unit === '服务器节点' ? '个节点' : '条代理'}`}</span>${selection.size ? `<button type="button" class="text-btn" data-action="clear-${kind}-selection" ${state.busy ? 'disabled' : ''}>取消选择</button>` : ''}<div class="actions workspace-page-controls">${btn('上一页',previous,'sm','',`aria-label="${unit}上一页" ${page <= 1 || state.busy ? 'disabled' : ''}`)}<span>${page} / ${pages}</span>${btn('下一页',next,'sm','',`aria-label="${unit}下一页" ${page >= pages || state.busy ? 'disabled' : ''}`)}</div></div>`;
  }

  function proxiesView() {
    const filtered = filteredProxies();
    const pageCount = Math.max(1, Math.ceil(filtered.length / pageSize));
    state.pageIndex = Math.min(state.pageIndex, pageCount);
    const items = filtered.slice((state.pageIndex - 1) * pageSize, state.pageIndex * pageSize);
    const selectedCount = state.selected.size;
    const disabled = state.busy ? 'disabled' : '';
    const progress = state.proxyCheckProgress;
    const checkLabel = progress ? `正在检测 ${progress.done}/${progress.total}` : '检测';
    return `${heading(admin() ? '代理管理' : '我的代理','导入原代理，获取可以直接使用的转发入口。', btn('批量导出','export-proxies','','download') + btn('导入代理','import-proxies','primary','plus'))}${guide('proxies', guideContent.proxies)}<div class="hint section-gap">${icon('info')}<span>导入默认使用共享入口，不占用独立端口。复制按钮也是共享入口；需要兼容必须独立端口的软件时，再从“端口设置”申请，空闲后可自动回收。</span></div><section class="card proxy-workspace"><div class="toolbar"><div class="search-box">${icon('search')}<input id="proxy-search" type="search" placeholder="搜索名称、地址或端口" aria-label="搜索代理" value="${esc(state.search)}"></div><div class="actions">${admin() ? `<div class="tabs"><button type="button" class="tab ${state.scope === 'own' ? 'active' : ''}" data-action="scope-own">我的代理</button><button type="button" class="tab ${state.scope === 'all' ? 'active' : ''}" data-action="scope-all">全平台</button></div>` : ''}<select id="proxy-filter" aria-label="筛选代理状态"><option value="all" ${state.filter === 'all' ? 'selected' : ''}>全部状态</option><option value="ready" ${state.filter === 'ready' ? 'selected' : ''}>可用</option><option value="error" ${state.filter === 'error' ? 'selected' : ''}>检测失败</option><option value="pending" ${state.filter === 'pending' ? 'selected' : ''}>待检测</option><option value="disabled" ${state.filter === 'disabled' ? 'selected' : ''}>已停用</option></select>${iconBtn('刷新代理列表','refresh','refresh')}</div></div>
      ${workspaceSelection('proxy',items,filtered,state.selected,state.pageIndex,pageCount,'代理')}
      ${selectedCount || progress ? `<div class="selection-bar workspace-batch"><span>操作选中的 ${num(selectedCount)} 条代理</span><div class="actions">${btn(checkLabel,'check-selected','sm','activity',disabled + (progress ? ' aria-busy="true"' : ''))}${progress ? btn('停止检测','cancel-batch-check','sm','close','data-kind="proxies"') : ''}${btn('导出','export-proxies','sm','download',disabled)}${btn('启用','enable-selected','sm','',disabled)}${btn('停用','disable-selected','sm','',disabled)}${btn('删除','delete-selected','sm danger','',disabled)}</div></div>` : ''}
      ${items.length ? proxyTable(items) : state.proxies.length ? empty('没有找到匹配的代理','尝试调整搜索内容或状态筛选。',btn('重置筛选','clear-filter','soft','refresh'),'search') : empty('你的代理工作台，准备好了','粘贴代理列表或导入文件，为每一条原代理生成自己的入口。',btn('导入第一批代理','import-proxies','soft','plus'))}<div class="pagination"><span>共 ${num(filtered.length)} 条 · 每页 ${pageSize} 条</span><div class="actions">${btn('上一页','previous-page','sm','','aria-label="上一页" ' + (state.pageIndex <= 1 ? 'disabled' : ''))}<span>${state.pageIndex} / ${pageCount}</span>${btn('下一页','next-page','sm','','aria-label="下一页" ' + (state.pageIndex >= pageCount ? 'disabled' : ''))}</div></div></section>`;
  }

  function usersView() {
    const pages = Math.max(1, Math.ceil(state.users.length / pageSize));
    state.userPageIndex = Math.min(state.userPageIndex, pages);
    const items = state.users.slice((state.userPageIndex - 1) * pageSize, state.userPageIndex * pageSize);
    const selectable = state.users.filter(u => u.id !== state.user.id);
    const selectedCount = state.userSelected.size;
    const rows = items.map(u => {
      const accessEnabled = u.accessEnabled ?? u.enabled;
      const reason = !u.enabled ? '已停用' : accessEnabled ? '已启用' : u.accessState === 'expired' ? '已到期' : '未激活';
      return `<tr data-user-id="${esc(u.id)}"><td class="check-cell"><input type="checkbox" data-action="select-user" data-id="${esc(u.id)}" aria-label="选择账户 ${esc(u.name)}" ${state.userSelected.has(u.id) ? 'checked' : ''} ${u.id === state.user.id || state.busy ? 'disabled' : ''}></td><td><div class="proxy-name"><span class="avatar">${esc((u.name || 'U').slice(0,1).toUpperCase())}</span><div><div class="proxy-title">${esc(u.name)}${u.id === state.user.id ? '<span class="caption"> · 你</span>' : ''}</div><div class="proxy-sub">${esc(u.email)}</div></div></div></td><td><span class="badge ${u.role==='admin' ? 'purple' : 'blue'}">${u.role==='admin' ? '管理员' : '普通用户'}</span><div class="proxy-sub user-invitation" title="${esc(u.accessExpiresAt ? expiryDate(u.accessExpiresAt) : accessLabel(u))}">${esc(accessLabel(u))}</div>${u.accessExpiresAt ? `<div class="proxy-sub user-invitation">${esc(expiryDate(u.accessExpiresAt))} 到期</div>` : ''}</td><td><span class="badge ${accessEnabled ? 'success' : u.enabled ? 'pending' : ''}" title="${esc(humanError(u.disabledReason || ''))}">${reason}</span></td><td><strong class="user-traffic">${bytes(u.trafficBytes)}</strong><div class="proxy-sub">${num(u.proxyCount)} 条代理</div></td><td class="muted">${fullDate(u.createdAt)}</td><td><div class="row-actions user-row-actions">${u.id === state.user.id ? '<span class="caption">当前登录账户</span>' : (u.role === 'user' ? iconBtn('补充时长','activate-user','key',u.id,'',state.busy || !u.enabled || u.accessPermanent ? 'disabled' : '') : '')+btn('调整权限','edit-user','sm','settings',`data-id="${esc(u.id)}" ${state.busy ? 'disabled' : ''}`)+iconBtn('删除账户','delete-user','delete',u.id,'danger',state.busy ? 'disabled' : '')}</div></td></tr>`;
    }).join('');
    return `${heading('用户管理','同一系统，不同权限。管理账户和接入状态。',btn('激活码管理','manage-invitations','','key')+btn('刷新','refresh','','refresh'))}${guide('users', guideContent.users)}<div class="stat-grid">${stat('全部账户',num(state.users.length),'已注册的持久化账户','users')}${stat('启用账户',num(state.users.filter(u=>u.accessEnabled ?? u.enabled).length),'可以登录和接入代理','shield','green')}${stat('管理员',num(state.users.filter(u=>u.role==='admin').length),'拥有平台管理权限','key','blue')}${stat('普通用户',num(state.users.filter(u=>u.role==='user').length),'只管理自己的代理','user','orange')}</div><section class="card users-workspace"><div class="card-header"><div><h2>账户列表</h2><p>到期或停用会阻止登录与接入；补充时长保留数据，删除账户会移除其全部代理。</p></div><span class="badge purple">${num(state.users.length)} 个账户</span></div>
      ${workspaceSelection('user',items.filter(u => u.id !== state.user.id),selectable,state.userSelected,state.userPageIndex,pages,'账户')}
      ${selectedCount ? `<div class="selection-bar workspace-batch"><span>当前登录账户不参与批量操作</span><div class="actions">${btn('启用所选','enable-selected-users','sm','power',state.busy ? 'disabled' : '')}${btn('停用所选','disable-selected-users','sm','',state.busy ? 'disabled' : '')}${btn('删除所选','delete-selected-users','sm danger','delete',state.busy ? 'disabled' : '')}</div></div>` : ''}
      <div class="table-wrap user-table"><table><thead><tr><th class="check-cell"></th><th>用户</th><th>角色 / 使用期限</th><th>状态</th><th>已用流量</th><th>注册时间</th><th style="text-align:right">操作</th></tr></thead><tbody>${rows}</tbody></table></div><div class="pagination"><span>共 ${num(state.users.length)} 个账户 · 每页 ${pageSize} 个</span><div class="actions">${btn('上一页','previous-user-page','sm','',state.userPageIndex <= 1 ? 'disabled' : '')}<span>${state.userPageIndex} / ${pages}</span>${btn('下一页','next-user-page','sm','',state.userPageIndex >= pages ? 'disabled' : '')}</div></div></section>`;
  }

  function filteredServerNodes() {
    const query = state.serverSearch.toLowerCase().trim();
    return state.serverNodes.filter(node => (!query || `${node.name} ${node.ipv4 || ''} ${node.ipv6 || ''} ${node.hostname || ''} ${node.port} ${node.endpointUsername}`.toLowerCase().includes(query)) && (state.serverFilter === 'all' || state.serverFilter === 'running' && node.running || state.serverFilter === 'disabled' && (!node.enabled || node.status === 'disabled') || state.serverFilter === 'error' && node.enabled && node.status !== 'disabled' && !node.running));
  }

  function serversView() {
    const filtered = filteredServerNodes();
    const pages = Math.max(1, Math.ceil(filtered.length / pageSize));
    state.serverPageIndex = Math.min(state.serverPageIndex, pages);
    const items = filtered.slice((state.serverPageIndex - 1) * pageSize, state.serverPageIndex * pageSize);
    const status = state.serverStatus;
    const rows = items.map(node => {
      const disabled = !node.enabled || node.status === 'disabled';
      const ownerBlocked = node.enabled && node.status === 'disabled';
      const detail = ownerBlocked ? '所属管理员已停用或权限已变更' : node.portError || node.lastError ? humanError(node.portError || node.lastError) : `${num(node.activeConnections)} 条连接`;
      return `<tr data-server-node-id="${esc(node.id)}"><td class="check-cell server-node-select"><input type="checkbox" data-action="select-server" data-id="${esc(node.id)}" aria-label="选择服务器节点 ${esc(node.name)}" ${state.serverSelected.has(node.id) ? 'checked' : ''} ${state.busy ? 'disabled' : ''}></td>
        <td class="server-node-name"><div class="proxy-name"><div class="proxy-symbol">${icon('proxy')}</div><div><div class="proxy-title" title="${esc(node.name)}">${esc(node.name)}</div><div class="proxy-sub">长期有效 · ${fullDate(node.createdAt)}</div></div></div></td>
        <td class="server-node-address"><span class="mono" title="${esc(node.hostname || node.ipv4 || node.ipv6 || '')}">${esc(node.hostname || node.ipv4 || node.ipv6 || '尚未设置地址')}</span><div class="proxy-sub">${node.ipv4 ? 'IPv4' : ''}${node.ipv4 && node.ipv6 ? ' / ' : ''}${node.ipv6 ? 'IPv6' : ''}${node.hostname ? ' · 域名' : ''} · 端口 ${esc(node.port)}</div></td>
        <td class="server-node-status"><span class="badge ${disabled ? '' : node.running ? 'success' : 'error'}">${disabled ? '已停用' : node.running ? '运行中' : '监听失败'}</span><div class="server-node-error" title="${esc(detail)}">${esc(detail)}</div></td>
        <td class="server-node-user"><span class="mono" title="${esc(node.endpointUsername)}">${esc(node.endpointUsername)}</span><div class="proxy-sub">独立接入账密</div></td>
        <td class="server-node-actions"><div class="row-actions">${btn('复制配置','export-server-node','sm','copy',`data-id="${esc(node.id)}" ${disabled || !node.running ? 'disabled' : ''}`)}${iconBtn('编辑服务器节点','edit-server-node','edit',node.id)}${iconBtn(node.enabled ? '停用服务器节点' : '启用服务器节点','toggle-server-node','power',node.id)}${iconBtn('删除服务器节点','delete-server-node','delete',node.id,'danger')}</div></td>
      </tr>`;
    }).join('');
    return `<div class="servers-workspace">${heading('服务器节点','把这台服务器的出口，变成随处可用的代理。',btn('部署说明','server-deployment-guide','soft','info')+btn('刷新状态','refresh','','refresh')+btn('创建服务器节点','create-server-node','primary','plus'))}${guide('servers', guideContent.servers)}
      <div class="hint section-gap">${icon('globe')}<span>直接使用当前服务器出口，无需机场或原代理。每个节点独立账密、长期有效；公网服务器部署后，可在本地和其他服务器使用。</span></div>
      <div class="stat-grid">${stat('服务器节点',num(status.total ?? state.serverNodes.length),'管理员创建的独立入口','proxy')}${stat('正在运行',num(status.running ?? state.serverNodes.filter(node => node.running).length),'HTTP / SOCKS5 混合接入','shield','green')}${stat('当前连接',num(status.activeConnections),'停用后已有连接继续传输','activity','blue')}${stat('本次运行流量',bytes(status.trafficBytes),'服务重启后重新计数','traffic','orange')}</div>
      <section class="card"><div class="toolbar"><div class="search-box">${icon('search')}<input id="server-node-search" type="search" placeholder="搜索名称、地址或用户名" aria-label="搜索服务器节点" value="${esc(state.serverSearch)}"></div><div class="actions"><select id="server-node-filter" aria-label="筛选服务器节点状态">${[['all','全部状态'],['running','运行中'],['error','监听失败'],['disabled','已停用']].map(([value,label]) => `<option value="${value}" ${state.serverFilter === value ? 'selected' : ''}>${label}</option>`).join('')}</select>${iconBtn('刷新服务器节点','refresh','refresh')}</div></div>
      ${workspaceSelection('server',items,filtered,state.serverSelected,state.serverPageIndex,pages,'服务器节点')}
      ${state.serverSelected.size ? `<div class="selection-bar workspace-batch"><span>已建立的连接继续传输</span><div class="actions">${btn('启用所选','enable-selected-servers','sm','power',state.busy ? 'disabled' : '')}${btn('停用所选','disable-selected-servers','sm','',state.busy ? 'disabled' : '')}${btn('删除所选','delete-selected-servers','sm danger','delete',state.busy ? 'disabled' : '')}</div></div>` : ''}
      ${items.length ? `<div class="table-wrap server-node-table"><table><thead><tr><th class="check-cell"></th><th>节点名称</th><th>接入地址</th><th>状态</th><th>用户名</th><th class="server-node-actions-heading">操作</th></tr></thead><tbody>${rows}</tbody></table></div>` : state.serverNodes.length ? empty('没有找到匹配的节点','尝试调整搜索内容或状态筛选。',btn('重置筛选','clear-server-node-filter','soft','refresh'),'search') : empty('给这台服务器一个代理入口','自动识别服务器地址，生成带独立账密的 HTTP、SOCKS5 配置和 Clash 订阅。',btn('创建第一个节点','create-server-node','soft','plus'),'globe')}
      <div class="pagination"><span>共 ${num(filtered.length)} 个节点</span><div class="actions">${btn('上一页','previous-server-page','sm','',state.serverPageIndex <= 1 ? 'disabled' : '')}<span>${state.serverPageIndex} / ${pages}</span>${btn('下一页','next-server-page','sm','',state.serverPageIndex >= pages ? 'disabled' : '')}</div></div></section><p class="server-node-footnote">接入端口需在服务器防火墙／云安全组中放行。IPv4 与 IPv6 的实际出口由服务器网络决定，自动识别结果可手动覆盖。</p></div>`;
  }

  function relayOverview() {
    const r = state.relay || {};
    if ((r.mode || state.settings.relayMode) === 'direct') return `<section class="card relay-overview section-gap"><div class="relay-summary"><div class="relay-current"><span class="eyebrow">CURRENT SERVER</span><h2>服务器直连</h2><p>当前服务器直接连接原代理，不经过额外中转。</p></div><div class="relay-summary-metrics"><div><span>选择方式</span><strong>服务器直连</strong></div><div><span>接入出口</span><strong>当前服务器</strong></div><div><span>保持中的连接</span><strong>${num(Object.values(r.bridgeConnections || {}).reduce((sum,b)=>sum+Number(b.activeConnections||0),0))}</strong></div></div></div><div class="relay-summary-footer"><span>请在代理管理检测原代理的完整链路</span><a href="#proxies" class="btn sm">${icon('activity')}检测原代理</a></div></section>`;
    const candidates = r.candidates || [];
    const active = Object.values(r.bridgeConnections || {}).reduce((sum, b) => sum + Number(b.activeConnections || 0), 0);
    const fixed = state.bridges.find(b => b.id === (r.currentBridgeId || state.settings.defaultBridgeId));
    const recent = r.mode === 'auto' ? r.lastScanAt : bridgeHealth(fixed || {}).lastCheckedAt;
    const checking = r.checking || state.bridgeChecking.has(fixed?.id);
    const checkSummary = r.recoveryPending ? `${icon('refresh','spinning')}正在加速恢复 · 新连接实际尝试候选` : checking ? `${icon('refresh','spinning')}正在检测${r.mode === 'auto' ? '候选' : '当前'}节点` : `最近检测：${date(recent)}`;
    return `<section class="card relay-overview section-gap"><div class="relay-summary"><div class="relay-current"><span class="eyebrow">${r.mode === 'auto' ? 'AUTO RELAY' : 'FIXED RELAY'}</span><h2>${esc(r.currentBridgeName || '尚未选定中转')}</h2><p>${r.mode === 'auto' ? '新连接失败会尝试其他候选；已建立连接保持原节点。' : '现有连接保持原节点；仅新连接使用该固定节点。'}</p></div><div class="relay-summary-metrics"><div><span>选择方式</span><strong>${r.mode === 'auto' ? '自动优选' : '固定节点'}</strong></div><div><span>可用候选</span><strong>${num(candidates.filter(b => b.healthy === true).length)} <small>/ ${num(candidates.length)}</small></strong></div><div><span>保持中的连接</span><strong>${num(active)}</strong></div></div></div><div class="relay-summary-footer"><span>${checkSummary}${r.lastSwitchAt ? ` · 最近切换：${date(r.lastSwitchAt)}` : ''}</span><div class="actions">${state.page === 'bridges' ? btn('立即检测','scan-relay','','activity',checking || state.busy ? 'disabled' : '') : '<a href="#bridges" class="text-btn caption">管理中转 '+icon('arrow')+'</a>'}</div></div></section>`;
  }

  function bridgesView() {
    const filtered = filteredBridges();
    const pages = Math.max(1, Math.ceil(filtered.length / bridgePageSize));
    state.bridgePageIndex = Math.min(state.bridgePageIndex, pages);
    const items = bridgePageItems(filtered);
    const selected = state.bridgeSelected.size;
    const hiddenSelected = selected - filtered.filter(b => state.bridgeSelected.has(b.id)).length;
    const candidateCount = (state.settings.relayCandidateIds || []).length;
    const filterOptions = [['all','全部状态'],['healthy','检测可用'],['failed','检测失败'],['unchecked','尚未检测'],['candidate','优选候选'],['disabled','已停用']];
    const progress = state.bridgeCheckProgress;
    const batchText = progress ? `正在检测 ${progress.done}/${progress.total}` : '批量测速';
    return `${heading('中转节点','选好中转，管理订阅。现有连接始终保持原节点。',btn('管理订阅','manage-subscriptions','','grid')+btn('导入订阅','import-bridges','','download')+btn('添加节点','add-bridge','primary','plus'))}${guide('bridges', guideContent.bridges)}
      <div class="bridge-workspace">${relayOverview()}
      <section class="card section-gap"><div class="relay-toolbar"><div class="relay-mode-control"><label for="relay-mode-quick">中转方式</label><select id="relay-mode-quick" aria-label="中转方式"><option value="manual" ${state.settings.relayMode !== 'auto' ? 'selected' : ''}>固定节点</option><option value="auto" ${state.settings.relayMode === 'auto' ? 'selected' : ''}>自动优选</option></select><span class="candidate-count">候选 ${num(candidateCount)} / 50</span></div><div class="actions">${btn('选择香港候选','select-hk-candidates','sm','globe')}<a href="#settings" class="btn sm">${icon('settings')}优选设置</a></div></div><div class="relay-toolbar-note">单独勾选候选参与自动优选，操作选择用于测速与批量管理。香港快捷选择依据节点名称，请确认供应商允许对应出口。</div></section>
      <section class="card bridge-list"><div class="toolbar bridge-filters"><div class="search-box">${icon('search')}<input id="bridge-search" type="search" placeholder="搜索节点、服务器或订阅地址" aria-label="搜索中转节点或订阅地址" value="${esc(state.bridgeSearch)}"></div><select id="bridge-subscription-filter" aria-label="筛选订阅来源"><option value="all" ${state.bridgeSubscription === 'all' ? 'selected' : ''}>全部订阅 · ${num(state.bridges.length)} 节点</option>${state.subscriptions.map(s => `<option value="${esc(s.id)}" ${state.bridgeSubscription === s.id ? 'selected' : ''}>${esc(s.name)} · ${num(s.nodeCount)} · ${esc(s.urlDisplay || '配置导入')}</option>`).join('')}<option value="manual" ${state.bridgeSubscription === 'manual' ? 'selected' : ''}>手动添加的节点</option>${state.bridgeSubscription === 'matched' ? '<option value="matched" selected>订阅地址匹配结果</option>' : ''}</select><select id="bridge-status-filter" aria-label="筛选节点状态">${filterOptions.map(([value,label]) => `<option value="${value}" ${state.bridgeFilter === value ? 'selected' : ''}>${label}</option>`).join('')}</select>${iconBtn('刷新节点列表','refresh','refresh')}</div>
      <div class="bridge-selection-tools"><label class="page-select"><input type="checkbox" data-action="select-bridge-page" aria-label="选择本页所有节点" ${items.length && items.every(b => state.bridgeSelected.has(b.id)) ? 'checked' : ''} ${!items.length ? 'disabled' : ''}><span>选择本页</span></label><button type="button" class="text-btn" data-action="select-filtered-bridges" ${!filtered.length ? 'disabled' : ''}>全选筛选结果（${num(filtered.length)}）</button><span class="bridge-total">${selected ? `已选 ${num(selected)} 条${hiddenSelected ? ` · ${num(hiddenSelected)} 条在其他筛选中` : ''}` : `共 ${num(filtered.length)} 个节点`}</span>${selected ? '<button type="button" class="text-btn" data-action="clear-bridge-selection">取消选择</button>' : ''}</div>
      ${selected || progress ? `<div class="selection-bar bridge-batch"><div class="actions">${btn(batchText,'check-selected-bridges','sm','activity',progress || state.busy ? 'disabled' : '')}${progress ? btn('停止检测','cancel-batch-check','sm','close','data-kind="bridges"') : ''}${btn('加入优选','add-selected-candidates','sm','plus',state.busy ? 'disabled' : '')}${btn('移出优选','remove-selected-candidates','sm','close',state.busy ? 'disabled' : '')}${btn('删除所选','delete-selected-bridges','sm danger','delete',state.busy ? 'disabled' : '')}</div><span>操作选择不会更改当前中转</span></div>` : ''}
      ${items.length ? bridgeTable(items) : state.bridges.length ? empty('没有找到匹配的节点','调整关键词、订阅来源或状态，重新找到需要的节点。',btn('重置筛选','clear-bridge-filter','soft','refresh'),'search') : empty('添加第一个境外中转','导入机场订阅，或添加自己的 HTTP / SOCKS5 中转节点。',btn('导入订阅','import-bridges','soft','download'),'globe')}
      <div class="pagination"><span>共 ${num(filtered.length)} 条 · 每页 ${bridgePageSize} 条</span><div class="actions">${btn('上一页','previous-bridge-page','sm','',state.bridgePageIndex <= 1 ? 'disabled' : '')}<span>${state.bridgePageIndex} / ${pages}</span>${btn('下一页','next-bridge-page','sm','',state.bridgePageIndex >= pages ? 'disabled' : '')}</div></div></section><p class="bridge-footnote">没有原代理时检测「节点 → 检测网站」自身可用性；有原代理时检测完整中转链路，结果分别标注「节点直连」和「完整链路」。测速不改变优选范围。来源 IP 有白名单时，请固定使用已登记的出口。</p></div>`;
  }

  // The backend stores the health of a relay node as a word ("healthy",
  // "error" or "unknown"), not as a boolean, so the status of a node is
  // derived from the node itself. A node that was never checked has no
  // verdict at all, and is reported as unchecked rather than as failed.
  function bridgeHealth(bridge) {
    const source = bridge || {};
    const candidate = (state.relay.candidates || []).find(c => c.id === source.id);
    const raw = String(source.health || candidate?.health || '').toLowerCase();
    let healthy = raw === 'healthy' ? true : raw === 'error' ? false : null;
    if (healthy == null && candidate && typeof candidate.healthy === 'boolean') healthy = candidate.healthy;
    return {
      healthy,
      latencyMs: source.latencyMs ?? null,
      exitIp: source.exitIp || '',
      lastCheckedAt: source.lastCheckedAt || null,
      lastError: source.lastError || '',
      checkScope: source.checkScope || source.healthScope || '',
      chainError: source.chainError || '',
    };
  }

  // applyBridgeHealth writes a check result onto the stored node, so that a
  // node keeps the same shape whether its result comes from the listing or
  // from a check that was just run.
  function applyBridgeHealth(bridge, item) {
    if (!bridge || !item) return null;
    const raw = String(item.health ?? '').toLowerCase();
    const healthy = raw === 'healthy' ? true : raw === 'error' ? false : null;
    if (raw) bridge.health = raw;
    bridge.healthy = healthy ?? Boolean(item.healthy);
    bridge.latencyMs = item.latencyMs ?? 0;
    bridge.exitIp = item.exitIp || '';
    bridge.lastError = item.lastError || '';
    bridge.checkScope = item.checkScope || item.healthScope || bridge.checkScope || 'node';
    bridge.chainError = item.chainError || '';
    // The check answer does not carry the timestamp, so it is taken here.
    bridge.lastCheckedAt = item.lastCheckedAt || bridge.lastCheckedAt || new Date().toISOString();
    delete bridge.checkRequestError;
    return healthy;
  }

  function filteredBridges() {
    const query = state.bridgeSearch.toLowerCase().trim();
    const candidates = new Set(state.settings.relayCandidateIds || []);
    return state.bridges.filter(b => {
      const sources = b.subscriptions || [];
      const sourceIds = b.subscriptionIds || sources.map(s => s.id);
      const sourceMatch = state.bridgeSubscription === 'all' || state.bridgeSubscription === 'manual' && !sourceIds.length || state.bridgeSubscription === 'matched' && sourceIds.some(id => state.bridgeMatchedSources.includes(id)) || sourceIds.includes(state.bridgeSubscription);
      const queryMatch = !query || `${b.name} ${b.server} ${b.port || ''} ${sources.map(s => `${s.name} ${s.urlDisplay || ''}`).join(' ')}`.toLowerCase().includes(query);
      const health = bridgeHealth(b);
      // The status filter works on the same verdict as the table, so a node
      // that was never checked is listed as unchecked instead of as failed.
      const statusMatch = state.bridgeFilter === 'all' || state.bridgeFilter === 'healthy' && health.healthy === true || state.bridgeFilter === 'failed' && health.healthy === false || state.bridgeFilter === 'unchecked' && health.healthy == null || state.bridgeFilter === 'candidate' && candidates.has(b.id) || state.bridgeFilter === 'disabled' && !b.enabled;
      return sourceMatch && queryMatch && statusMatch;
    });
  }

  function bridgePageItems(filtered = filteredBridges()) {
    return filtered.slice((state.bridgePageIndex - 1) * bridgePageSize, state.bridgePageIndex * bridgePageSize);
  }

  function bridgeTable(items) {
    const candidates = new Set(state.settings.relayCandidateIds || []);
    const currentId = state.settings.relayMode==='direct' ? null : state.relay.currentBridgeId || (state.settings.relayMode !== 'auto' ? state.settings.defaultBridgeId : null);
    const rows = items.map(b => {
      const health = bridgeHealth(b);
      const active = state.relay.bridgeConnections?.[b.id]?.activeConnections || 0;
      const checking = state.bridgeChecking.has(b.id);
      const current = b.id === currentId;
      const sources = b.subscriptions || [];
      const sourceTitle = sources.map(s => `${s.name}${s.urlDisplay ? ` · ${s.urlDisplay}` : ''}`).join('\n');
      const unsupported = b.supported === false;
      const result = unsupported ? '<span class="badge pending">协议不支持</span>' : checking ? '<span class="badge purple">检测中</span>' : b.checkRequestError ? '<span class="badge pending">检测未完成</span>' : health.healthy === true ? `<span class="badge success">${num(health.latencyMs)} ms</span>` : health.healthy === false ? '<span class="badge error">检测失败</span>' : '<span class="badge pending">尚未检测</span>';
      const checkScope = health.checkScope || health.healthScope;
      // The backend reports the scope of a check as "node" or "chain".
      const checkLabel = checkScope === 'node' ? '节点直连' : checkScope === 'chain' ? '完整链路' : '检测结果';
      const chainWarning = health.healthy === true && !!health.chainError;
      const detail = unsupported ? `工作台只支持 HTTP / HTTPS / SOCKS5，${esc(String(b.type || '').toUpperCase())} 节点不能作为中转` : b.checkRequestError || (chainWarning ? '节点可用，原代理链路未通过' : health.lastError ? `${checkLabel} · ${humanError(health.lastError)}` : health.lastCheckedAt ? `${checkLabel} · ${date(health.lastCheckedAt)}` : '可直接单独测速');
      const detailTitle = chainWarning ? `${detail}：${humanError(health.chainError)}` : detail;
      return `<tr class="${current ? 'current-node' : ''} ${state.bridgeSelected.has(b.id) ? 'node-selected' : ''}" data-node-id="${esc(b.id)}"><td class="check-cell node-select"><input type="checkbox" data-action="select-bridge" data-id="${esc(b.id)}" aria-label="选择节点 ${esc(b.name)}" ${state.bridgeSelected.has(b.id) ? 'checked' : ''}></td><td class="node-main"><div class="node-title-line"><strong title="${esc(b.name)}">${esc(b.name)}</strong>${current ? '<span class="badge purple">使用中</span>' : !b.enabled ? '<span class="badge">已停用</span>' : ''}</div><div class="node-address mono" title="${esc(b.server)}${b.port ? `:${esc(b.port)}` : ''}">${esc(b.server)}${b.port ? `:${esc(b.port)}` : ''}<span>${b.type === 'mihomo' ? '机场节点' : esc(String(b.type).toUpperCase())}</span></div></td><td class="node-source"><span class="source-label" title="${esc(sourceTitle || '手动添加的节点')}">${esc(sources[0]?.name || '手动添加')}${sources.length > 1 ? `<small> +${sources.length - 1}</small>` : ''}</span><span class="node-source-url mono">${esc(sources[0]?.urlDisplay || (sources.length ? '配置导入' : '自建中转'))}</span></td><td class="node-health">${result}<span class="node-check-detail ${health.lastError && !chainWarning ? 'is-error' : ''}" title="${esc(detailTitle)}">${esc(detail)}</span></td><td class="node-candidate"><label title="勾选后参与自动优选"><input type="checkbox" data-action="candidate-bridge" data-id="${esc(b.id)}" aria-label="${esc(b.name)}参与自动优选" ${candidates.has(b.id) && !unsupported ? 'checked' : ''} ${!b.enabled || unsupported || state.busy ? 'disabled' : ''}><span>候选</span></label><small>${num(active)} 条连接</small></td><td class="node-actions"><div class="row-actions">${btn(checking ? '检测中' : '测速','check-bridge',`sm node-speed${checking ? ' is-loading' : ''}`,'activity',`data-id="${esc(b.id)}" title="检测节点自身或完整链路时延" ${checking || !b.enabled || unsupported || state.busy ? 'disabled' : ''}`)}${iconBtn('更多节点操作','bridge-more','menu',b.id)}</div></td></tr>`;
    }).join('');
    return `<div class="table-wrap bridge-table"><table><thead><tr><th class="check-cell"></th><th>节点 / 地址</th><th>订阅来源</th><th>检测时延</th><th>自动优选</th><th class="node-actions-heading">操作</th></tr></thead><tbody>${rows}</tbody></table></div>`;
  }

  function renderBridgePage() {
    if (state.page !== 'bridges' || !state.user) return;
    const focused = document.activeElement;
    const id = focused?.id;
    const start = focused?.selectionStart;
    const end = focused?.selectionEnd;
    renderPage();
    const field = id && document.getElementById(id);
    if (field) {
      field.focus();
      try { if (start != null) field.setSelectionRange(start, end); } catch {}
    }
  }

  function settingsView() {
    const s = state.settings;
    const c = state.core;
    const actual = state.actual || {};
    const candidateIds = new Set(s.relayCandidateIds || []);
    const relayOptions = state.bridges.filter(b => b.enabled).map(b => `<option value="${esc(b.id)}" ${s.defaultBridgeId === b.id ? 'selected' : ''}>${esc(b.name)} · ${b.type === 'mihomo' ? '机场节点' : esc(b.type.toUpperCase())}</option>`).join('');
    return `${heading('系统设置','入口、注册与核心，在这里统一配置。',btn('刷新状态','refresh','','refresh'))}${guide('settings', guideContent.settings)}
      <div class="stat-grid port-stat-grid">${stat('独立端口占用',num(actual.individualPorts),'已申请的独立端口总数','proxy')}${stat('空闲可回收',num(actual.leasedPorts),'活跃连接期间不会回收','refresh','green')}${stat('固定保留',num(actual.pinnedPorts),'不参与自动空闲回收','lock','blue')}${stat('累计回收次数',num(actual.releasedPorts),'本次运行释放的独立端口','shield','orange')}</div>
      <div class="settings-layout"><section class="card">
        <div class="card-header"><div><h2>基础设置</h2><p>修改后保存，新的连接会使用最新配置。</p></div>${icon('settings')}</div>
        <div class="card-body"><form id="settings-form"><div id="settings-error"></div>
          <div class="toggle-row"><div><strong>开放用户注册</strong><small>关闭后，已有用户仍可以正常登录。</small></div><label class="switch"><input type="checkbox" name="registrationEnabled" aria-label="开放用户注册" ${s.registrationEnabled ? 'checked' : ''}></label></div>
          <div class="form-field"><label for="public-host">对外接入地址</label><input id="public-host" name="publicHost" value="${esc(s.publicHost)}" placeholder="例如 proxy.example.com"><span class="help">填写用户可以访问的域名或服务器 IP，不包含协议和端口。留空则使用访问工作台时的地址。</span></div>
          <div class="form-row"><div class="form-field"><label for="proxy-listen-host">代理监听地址</label><input id="proxy-listen-host" name="proxyListenHost" list="proxy-listen-options" value="${esc(s.proxyListenHost || actual.listenHost || '127.0.0.1')}" required><datalist id="proxy-listen-options"><option value="127.0.0.1">仅本机</option><option value="0.0.0.0">允许公网接入</option></datalist><span class="help">公网部署填 0.0.0.0，也可填本机实际绑定的 IP。</span></div><div class="form-field"><label for="proxy-shared-port">共享代理端口</label><input id="proxy-shared-port" name="proxySharedPort" type="number" min="1" max="65535" value="${esc(s.proxySharedPort || actual.sharedPort || 18792)}" required><span class="help">每条代理以独立凭据区分，HTTP / SOCKS5 共用。</span></div></div>
          <div class="hint section-gap">${icon('globe')}<span>公网使用需要放行共享端口${actual.sharedPort ? ` ${esc(actual.sharedPort)}` : ''}及独立端口范围${actual.portStart && actual.portEnd ? ` ${esc(actual.portStart)}–${esc(actual.portEnd)}` : ''}的 TCP 防火墙和云安全组。正在使用入口时禁止修改监听配置，现有连接继续保持。</span></div>
          <details class="advanced-settings port-settings"><summary>端口回收设置 ${icon('down')}</summary>
            <div class="form-row"><div class="form-field"><label for="port-idle-minutes">空闲回收时间（分钟）</label><input id="port-idle-minutes" name="individualPortIdleMinutes" type="number" min="1" max="10080" value="${esc(s.individualPortIdleMinutes ?? 60)}" required><span class="help">只回收允许空闲回收的独立端口。</span></div><div class="form-field"><label for="port-limit-user">每个用户独立端口上限</label><input id="port-limit-user" name="individualPortLimitPerUser" type="number" min="1" max="10000" value="${esc(s.individualPortLimitPerUser ?? 200)}" required><span class="help">固定端口也计入上限。</span></div></div>
            <div class="form-row"><div class="form-field"><label for="port-limit-total">全平台独立端口上限</label><input id="port-limit-total" name="individualPortTotalLimit" type="number" min="1" max="60000" value="${esc(s.individualPortTotalLimit ?? 2000)}" required><span class="help">同时受实际端口池容量限制。</span></div><div class="form-field port-pool"><label>端口池容量</label><strong>${num(actual.portPoolSize)} <small>个可选端口</small></strong><span class="help">${actual.portStart && actual.portEnd ? `${esc(actual.portStart)}–${esc(actual.portEnd)}` : '由网关配置决定'}</span></div></div>
            <div class="form-field"><label for="port-excluded-ranges">独立端口避让清单 <span class="muted">（可选）</span></label><input id="port-excluded-ranges" name="individualPortExcludedRanges" value="${esc(s.individualPortExcludedRanges || '')}" placeholder="23000,24000-24010" maxlength="500" spellcheck="false"><span class="help">填写其他项目预留的端口或范围，逗号分隔。只对新分配生效，已有固定端口不会改号。</span></div>
            <p class="caption">导入只生成共享入口，不要求填写期限。独立入口实际使用或重新导出会续租；活跃连接不回收，固定端口不回收。回收保留代理数据、凭据和共享入口。调低上限不会强制释放已有端口。</p>
            <p class="caption port-conflict-policy">分配时以实际独占监听结果为准，其他项目已占用的端口自动跳过。已有固定端口被占用时保留预约并显示冲突，不自动换号；共享入口仍可使用。</p>
          </details>
          <div class="settings-divider"><span>境外中转</span></div>
          <div class="form-field"><label for="relay-mode">中转方式</label><select id="relay-mode" name="relayMode"><option value="manual" ${!['auto','direct'].includes(s.relayMode) ? 'selected' : ''}>固定节点</option><option value="auto" ${s.relayMode === 'auto' ? 'selected' : ''}>自动优选 · 仅切换新连接</option><option value="direct" ${s.relayMode === 'direct' ? 'selected' : ''}>服务器直连</option></select><span class="help">服务器直连由当前服务器连接原代理，不经过额外中转。现有连接保持原路径。</span></div>
          <div id="relay-manual-fields" ${['auto','direct'].includes(s.relayMode) ? 'hidden' : ''}><div class="form-field"><label for="default-bridge">固定境外中转</label><select id="default-bridge" name="defaultBridgeId"><option value="">暂不设置</option>${relayOptions}</select><span class="help">新连接通过此节点连接原代理；改选不会中断已建立的连接。</span></div></div>
          <div id="relay-auto-fields" ${s.relayMode !== 'auto' ? 'hidden' : ''}>
            <div class="form-field"><div class="candidate-heading"><label>候选中转节点</label>${btn('选香港','settings-select-hk','sm','globe')}</div><div class="candidate-list">${state.bridges.filter(b => b.enabled).map(b => `<label class="candidate-option"><input type="checkbox" name="relayCandidateIds" value="${esc(b.id)}" ${candidateIds.has(b.id) ? 'checked' : ''}><span title="${esc(b.name)}">${esc(b.name)}</span></label>`).join('') || '<p class="caption">请先在中转节点中添加或导入节点。</p>'}</div><span class="help">只在勾选的节点中优选，最多 50 个。香港快捷选择依据名称标签，需确认实际出口地区。</span></div>
            <details class="advanced-settings"><summary>优选高级设置 ${icon('down')}</summary>
              <div class="form-row"><div class="form-field"><label for="relay-interval">检测间隔（秒）</label><input id="relay-interval" name="relayCheckIntervalSec" type="number" min="30" max="3600" value="${esc(s.relayCheckIntervalSec ?? 300)}" required></div><div class="form-field"><label for="relay-threshold">延迟改善达到（%）</label><input id="relay-threshold" name="relaySwitchThresholdPercent" type="number" min="0" max="90" value="${esc(s.relaySwitchThresholdPercent ?? 20)}" required></div></div>
              <div class="form-row"><div class="form-field"><label for="relay-failures">连续失败次数</label><input id="relay-failures" name="relayFailureThreshold" type="number" min="1" max="5" value="${esc(s.relayFailureThreshold ?? 2)}" required></div><div class="form-field"><label for="relay-hold">最短保持时间（秒）</label><input id="relay-hold" name="relayMinHoldSec" type="number" min="0" max="3600" value="${esc(s.relayMinHoldSec ?? 120)}" required></div></div>
              <p class="caption">达到改善幅度并经过保持时间后才切换；连续检测失败达到阈值时选择可用备用，避免频繁跳动。</p>
            </details>
          </div>
          <div class="settings-divider"><span>链路与核心</span></div>
          <div class="form-field"><label for="check-url">出口检测地址</label><input id="check-url" name="checkUrl" type="url" value="${esc(s.checkUrl || '')}" placeholder="http://api.ipify.org?format=json"><span class="help">返回出口 IP 的 HTTP / HTTPS 检测地址，用于验证完整代理链路。留空则使用默认地址 ${esc(DEFAULT_CHECK_URL)}。</span></div>
          <div class="form-field"><label for="core-path">核心程序路径</label><input id="core-path" name="corePath" value="${esc(s.corePath || '')}" placeholder="例如 /usr/local/bin/unicorn-core"><span class="help">可选。共享转发核心由工作台自身提供；只有改用外部核心时才需要填写路径。中转节点不依赖这一项。</span></div>
          <div class="form-actions"><button type="submit" class="btn primary">${icon('check')}保存设置</button></div>
        </form></div>
      </section><section class="card core-card">
        <div class="card-header"><h2>共享转发核心</h2>${icon('cpu')}</div>
        <div class="card-body"><div class="core-icon">${icon('cpu')}</div><div class="core-title"><h3>共享转发核心</h3><span class="badge ${c.running ? 'success' : ''}">${c.running ? '运行中' : '未运行'}</span></div><p class="caption">工作台自带的转发器，负责监听共享端口并把流量交给中转节点。</p>
          <div style="margin-top:24px"><div class="info-line"><span>中转节点</span><strong>${num(c.nodeCount)}</strong></div><div class="info-line"><span>进程 ID</span><strong class="mono">${esc(c.pid || '—')}</strong></div><div class="info-line"><span>核心版本</span><strong class="mono">${esc(c.version || '—')}</strong></div></div>
          ${c.pendingChanges ? `<div class="hint warning" style="margin-top:20px">${icon('info')}<span>有节点配置待应用，现有连接继续使用原核心。</span></div>` : ''}${c.lastError ? `<div class="form-error" style="margin-top:20px">${esc(c.lastError)}</div>` : ''}<div class="form-actions">${btn(c.running ? '停止核心' : '启动核心',c.running ? 'stop-core' : 'start-core',c.running ? '' : 'primary','power')}</div>
          <div class="hint">${icon('info')}<span>自动优选无需重启核心。有活跃连接时，停止操作会被拦截。自建 HTTP / HTTPS / SOCKS5 节点不依赖核心。</span></div>
        </div>
      </section></div>`;
  }

  function accountView() {
    const accessDetails = `<div class="info-line"><span>使用期限</span><strong id="account-access-state">${esc(accessLabel(state.user))}</strong></div>${!admin() ? `<div class="info-line"><span>到期时间</span><strong id="account-expiry">${state.user.accessPermanent ? '永久 · 不设到期时间' : esc(expiryDate(state.user.accessExpiresAt))}</strong></div>` : ''}`;
    return `${heading('账户信息','你的账户，你的独立工作空间。')}${guide('account', guideContent.account)}<div class="settings-layout"><div><section class="card section-gap"><div class="card-header"><h2>个人资料</h2>${icon('user')}</div><div class="card-body"><div class="proxy-name" style="margin-bottom:25px"><span class="avatar" style="width:54px;height:54px;font-size:22px;border-radius:16px">${esc((state.user.name || 'U').slice(0,1).toUpperCase())}</span><div><h3 style="font-size:18px">${esc(state.user.name)}</h3><span class="caption">${admin() ? '管理员' : '普通用户'}</span></div></div><div class="info-line"><span>邮箱地址</span><strong>${esc(state.user.email)}</strong></div><div class="info-line"><span>账户角色</span><strong>${admin() ? '管理员 · 拥有管理权限' : '普通用户 · 独立代理空间'}</strong></div><div class="info-line"><span>创建时间</span><strong>${fullDate(state.user.createdAt)}</strong></div>${accessDetails}<div class="form-actions">${!admin() && !state.user.accessPermanent ? btn('补充时长','activate-account','','key') : ''}${btn('退出当前账户','logout','','logout')}</div></div></section><section class="card"><div class="card-header"><div><h2>修改登录密码</h2><p>更新后，其他设备需要重新登录。</p></div>${icon('key')}</div><div class="card-body"><form id="password-form"><div id="password-error"></div><div class="form-field"><label for="current-password">当前密码</label><input id="current-password" name="currentPassword" type="password" required autocomplete="current-password" placeholder="请输入当前密码"></div><div class="form-row"><div class="form-field"><label for="new-password">新密码</label><input id="new-password" name="password" type="password" required minlength="8" maxlength="256" autocomplete="new-password" placeholder="至少 8 个字符"></div><div class="form-field"><label for="confirm-password">确认新密码</label><input id="confirm-password" name="confirmPassword" type="password" required minlength="8" maxlength="256" autocomplete="new-password" placeholder="再输入一次新密码"></div></div><div class="form-actions"><button type="submit" class="btn primary">${icon('check')}更新密码</button></div></form></div></section></div><section class="card" style="align-self:start"><div class="card-header"><h2>接入提示</h2>${icon('shield')}</div><div class="card-body"><div class="hint">${icon('lock')}<span>登录密码用于访问工作台。每条转发代理使用自己的接入凭据，请从代理列表复制或导出完整配置。</span></div><p class="caption" style="margin:19px 0">需要重新签发接入凭据时，在代理列表点击钥匙图标。原凭据随即失效，新的凭据可以再次复制。</p><a href="#proxies" class="btn soft">${icon('proxy')}前往我的代理</a></div></section></div>`;
  }

  function showModal(title, subtitle, body, footerHtml = '', wide = false) {
    modalFocus = document.activeElement;
    // The new modal replaces the old one, so the old busy mark is dropped
    // here; otherwise the new modal could not be closed.
    closeModal(true);
    modalRoot.innerHTML = `<div class="modal-backdrop"><section class="modal ${wide ? 'wide' : ''}" role="dialog" aria-modal="true" aria-labelledby="modal-title"><header class="modal-header"><div><h2 id="modal-title">${title}</h2><p>${subtitle}</p></div>${iconBtn('关闭窗口','close-modal','close')}</header><div class="modal-body">${body}</div>${footerHtml ? `<footer class="modal-footer">${footerHtml}</footer>` : ''}</section></div>`;
    document.body.style.overflow = 'hidden';
    setTimeout(() => modalRoot.querySelector('input:not([type="file"]),textarea,select,button')?.focus(), 30);
  }
  function closeModal(force = false) {
    // A busy modal is normally protected from an accidental close, but the
    // logout path and the recovery paths must be able to close it anyway,
    // otherwise a modal that was left busy can never be closed again.
    if (!force && modalRoot.dataset.busy === 'true') return;
    serverDetectionVersion++; serverExportVersion++; serverExportData = null;
    modalRoot.innerHTML = ''; document.body.style.overflow = ''; modalRoot.dataset.busy = '';
    for(const key of Object.keys(modalRoot.dataset)) if(key!=='busy')delete modalRoot.dataset[key];
    if (modalFocus?.isConnected) modalFocus.focus();
  }
  function modalBusy(value) {
    modalRoot.dataset.busy = value ? 'true' : '';
    modalRoot.querySelectorAll('button,input,textarea,select').forEach(el => { el.disabled = value; });
  }
  const formError = error => { const target = modalRoot.querySelector('#modal-error'); if (target) target.innerHTML = `<div class="form-error" role="alert">${esc(error.message)}</div>`; else toast(error.message, true); };

  function serverNodeModal(id) {
    const node = id ? state.serverNodes.find(item => item.id === id) : null;
    if (id && !node) return;
    const addressFields = `<div class="server-detection"><div><strong>${icon('globe')}服务器公网地址</strong><span id="server-detection-status">${node ? '可更新接入地址，监听端口与账密保持不变。' : '正在识别，可直接手动填写。'}</span></div>${btn('重新识别','detect-server-addresses','sm','refresh')}</div><div class="form-row"><div class="form-field"><label for="server-node-ipv4">IPv4 地址</label><input id="server-node-ipv4" name="ipv4" value="${esc(node?.ipv4 || '')}" placeholder="自动识别或手动填写" autocomplete="off"><span class="help" id="server-node-ipv4-help">${node?.ipv4 ? '已保存的 IPv4 接入地址。' : '暂无公网 IPv4，可手动填写。'}</span></div><div class="form-field"><label for="server-node-ipv6">IPv6 地址</label><input id="server-node-ipv6" name="ipv6" value="${esc(node?.ipv6 || '')}" placeholder="自动识别或手动填写" autocomplete="off"><span class="help" id="server-node-ipv6-help">${node?.ipv6 ? '已保存的 IPv6 接入地址。' : '暂无公网 IPv6，可手动填写。'}</span></div></div><div class="form-field"><label for="server-node-hostname">接入域名 <span class="muted">（可选）</span></label><input id="server-node-hostname" name="hostname" value="${esc(node?.hostname || '')}" placeholder="proxy.example.com" autocomplete="off"><span class="help">域名需要解析到这台服务器，填写后也可以按域名导出。</span></div>`;
  const createFields = `<details class="advanced-settings server-node-advanced" open><summary>接入端口与凭据 ${icon('down')}</summary><div class="form-row"><div class="form-field"><label for="server-node-listen-host">监听地址</label><input id="server-node-listen-host" name="listenHost" value="0.0.0.0" required list="server-node-listen-options"><datalist id="server-node-listen-options"><option value="0.0.0.0">允许公网接入</option><option value="127.0.0.1">仅本机</option><option value="::">IPv6 任意地址</option></datalist><span class="help">公网部署填 0.0.0.0，不要只监听 127.0.0.1。</span></div><div class="form-field"><label for="server-node-port">接入端口</label><input id="server-node-port" name="port" type="number" min="1" max="65535" value="${esc(state.actual?.sharedPort || 18792)}" required><span class="help">客户端连接这个端口接入节点。</span></div></div><div class="form-row"><div class="form-field"><label for="server-node-username">接入用户名</label><input id="server-node-username" name="endpointUsername" value="" maxlength="120" autocomplete="off" placeholder="留空自动生成"><span class="help">客户端连接时使用的独立账密。</span></div><div class="form-field"><label for="server-node-password">接入密码</label><input id="server-node-password" name="endpointPassword" type="password" autocomplete="new-password" placeholder="留空自动生成"><span class="help">留空将自动生成随机密码。</span></div></div></details>`;
  const ssFields = `<details class="advanced-settings server-node-advanced" open><summary>A 兼容 Shadowsocks 入口 <span>Clash 默认使用 SS 节点，协议与 A 项目一致 ${icon('down')}</span></summary><div class="toggle-row"><div><strong>启用 Shadowsocks 入口</strong><small>默认开启并单独监听端口；关闭后不能生成 A 兼容的 Clash 配置。</small></div><label class="switch"><input type="checkbox" name="ssEnabled" ${node?.ssEnabled || !node ? 'checked' : ''}></label></div><div class="form-row"><div class="form-field"><label for="server-node-ss-port">Shadowsocks 端口</label><input id="server-node-ss-port" name="ssPort" type="number" min="0" max="65535" value="${esc(node?.ssPort || 0)}"><span class="help">0 表示自动分配；必须与 HTTP/SOCKS5 端口不同。</span></div><div class="form-field"><label for="server-node-ss-method">加密方式</label><select id="server-node-ss-method" name="ssMethod"><option value="aes-256-gcm" ${node?.ssMethod === 'aes-256-gcm' || !node ? 'selected' : ''}>aes-256-gcm</option><option value="aes-128-gcm" ${node?.ssMethod === 'aes-128-gcm' ? 'selected' : ''}>aes-128-gcm</option><option value="chacha20-ietf-poly1305" ${node?.ssMethod === 'chacha20-ietf-poly1305' ? 'selected' : ''}>chacha20-ietf-poly1305</option></select></div></div><div class="form-field"><label for="server-node-ss-password">Shadowsocks 密码</label><input id="server-node-ss-password" name="ssPassword" type="password" autocomplete="new-password" placeholder="${node?.ssEnabled ? '留空保持现有密码' : '留空自动生成'}"><span class="help">密码只在管理员导出时显示，保存于加密配置中。</span></div><label class="port-pin-choice"><input type="checkbox" name="ssUdp" ${node?.ssUdp !== false ? 'checked' : ''}><span><strong>启用 UDP</strong><small>兼容 QUIC、DNS 等 UDP 流量；需要云安全组放行 UDP 端口。</small></span></label></details>`;
    showModal(node ? '编辑服务器节点' : '创建服务器节点',node ? '更新节点名称与对外地址，已有代理配置的端口与账密保持不变。' : '使用当前服务器出口，无需机场或原代理。',`<form id="server-node-form" ${node ? `data-id="${esc(node.id)}"` : ''} class="server-node-form"><div id="modal-error"></div><div class="form-field"><label for="server-node-name">节点名称</label><input id="server-node-name" name="name" value="${esc(node?.name || '')}" maxlength="120" required placeholder="例如：香港服务器 · 常用出口"></div>${addressFields}${node ? `<div class="server-node-listen-note mono">监听 ${esc(node.listenHost)}:${esc(node.port)} · 凭据保持不变</div>` : createFields}${ssFields}<div class="hint">${icon('shield')}<span>节点长期有效，不自动到期。停用或删除只停止新连接，已建立的连接继续传输。</span></div></form>`,btn('取消','close-modal')+`<button type="submit" form="server-node-form" class="btn primary">${icon(node ? 'check' : 'plus')}${node ? '保存节点' : '创建节点'}</button>`,true);
    if (!node) detectServerAddresses();
  }

  async function detectServerAddresses() {
    const form = modalRoot.querySelector('#server-node-form');
    if (!form) return;
    const version = ++serverDetectionVersion;
    const button = form.querySelector('[data-action="detect-server-addresses"]');
    const status = form.querySelector('#server-detection-status');
    const original = Object.fromEntries(['ipv4','ipv6'].map(family => [family, form.elements[family].value]));
    button.disabled = true; button.classList.add('is-loading');
    status.textContent = '正在识别服务器公网地址，可直接手动填写。';
    try {
      const result = await api('/admin/server-nodes/detect',{method:'POST'});
      if (version !== serverDetectionVersion || !form.isConnected) return;
      const addresses = result.addresses || {};
      for (const family of ['ipv4','ipv6']) {
        const field = form.elements[family];
        if (field.value === original[family] && addresses[family]) field.value = addresses[family];
        form.querySelector(`#server-node-${family}-help`).textContent = addresses[family] ? `已识别公网 ${family === 'ipv4' ? 'IPv4' : 'IPv6'}，可手动覆盖。` : `暂无公网 ${family === 'ipv4' ? 'IPv4' : 'IPv6'}，可手动填写。`;
      }
      const count = ['ipv4','ipv6'].filter(family => addresses[family]).length;
      status.textContent = count ? `已识别 ${count} 类公网地址，手动修改内容会保留。` : '未识别到公网地址，请手动填写服务器 IP 或域名。';
    } catch(error) {
      if (version === serverDetectionVersion && form.isConnected) status.textContent = `识别未完成：${error.message} 可手动填写后创建。`;
    } finally {
      if (version === serverDetectionVersion && button.isConnected) { button.disabled=false; button.classList.remove('is-loading'); }
    }
  }

  const serverExportFormats = [['http','HTTP URL'],['socks5','SOCKS5 URL'],['socks5h','SOCKS5h · 远端 DNS'],['ss','Shadowsocks URL'],['four','地址:端口:用户名:密码'],['userpass','用户名:密码@地址:端口'],['hostpass','地址:端口@用户名:密码'],['clash','Clash YAML']];
  const availableServerExportFormats = node => node?.ssEnabled ? serverExportFormats : serverExportFormats.filter(([format]) => format !== 'ss');
  function serverNetworkGuideText(node) {
    const proxyPort = node?.port || 'PROXY_PORT';
    const ssPort = node?.ssEnabled ? (node.ssPort || 'SS_PORT') : null;
    const ssUdp = node?.ssEnabled && node.ssUdp !== false;
    return [
      '服务器节点公网放行说明', '',
      '一、必须放行入站端口（云安全组 + 主机防火墙 + 容器端口映射）',
      `- TCP ${proxyPort}：HTTP、SOCKS5、SOCKS5H 和 Clash 中的 HTTP/SOCKS5 入口。`,
      ...(ssPort ? [`- TCP ${ssPort}：Shadowsocks 入口。`, ...(ssUdp ? [`- UDP ${ssPort}：Shadowsocks UDP/QUIC/DNS 流量。`] : [])] : []),
      '', '二、监听与地址',
      `- 应用必须监听公网接口（通常为 0.0.0.0 或 ::），不能只监听 127.0.0.1。当前记录监听：${node?.listenHost || '请在服务器节点设置中确认'}。`,
      '- 导出的 IPv4、IPv6 或域名必须从使用客户端所在网络可达；域名的 A/AAAA 记录要指向本机。',
      '- 如果服务运行在 Docker、NAT 或端口转发后面，宿主机和容器之间必须映射同样的端口。',
      '', '三、出站规则',
      '- 允许服务器向目标网站建立出站 TCP 连接；常见 HTTPS 至少需要 TCP 443，HTTP 至少需要 TCP 80。不要只开放入站而限制出站。',
      '- DNS 至少允许 TCP/UDP 53；启用 Shadowsocks UDP 时，还要允许服务器向目标地址建立出站 UDP。',
      '', '四、部署后验证（替换占位符，不要把密码写入日志）',
      `- 服务器本机：ss -lntup | grep -E ':(${proxyPort}${ssPort ? `|${ssPort}` : ''})\\b'`,
      '- 外部机器：nc -vz PUBLIC_HOST PORT',
      '- HTTP：curl -x "http://USER:PASSWORD@PUBLIC_HOST:PORT" https://api.ipify.org',
      '- SOCKS5H：curl --socks5-hostname USER:PASSWORD@PUBLIC_HOST:PORT https://api.ipify.org',
      ...(ssPort ? ['- Shadowsocks/Clash：导入导出配置后访问 https://api.ipify.org，并确认返回服务器出口 IP。'] : []),
      '', '只有端口监听、云安全组、主机防火墙、容器映射和出站规则全部满足，导出的地址才能在其他服务器或本地直接使用。'
    ].join('\n');
  }
  function serverDeploymentGuideText() {
    const nodes = state.serverNodes.map(node => `${node.name}: TCP ${node.port}${node.ssEnabled ? `；SS TCP/UDP ${node.ssPort}` : ''}`).join('\n');
    return [
      '新服务器部署手册与验收标准', '',
      '一、部署前准备（缺一不可）',
      '- 使用 Linux x86_64 或 arm64 服务器，具备 root 或 sudo 权限；服务器需要能访问外网 HTTPS。',
      '- 准备公网 IPv4、IPv6 或解析到本机的域名。导出地址不能使用 127.0.0.1 或局域网地址。',
      '- 云安全组和主机防火墙允许后续放行端口；Docker/NAT 场景要能把端口映射到应用。',
      '- 数据目录、SQLite 数据库和环境文件必须放在持久化磁盘，更新程序时不能覆盖。',
      '', '二、安装与启动',
      '- 编译静态二进制：CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o unicorn ./cmd/server',
      '- 或者使用 Docker：docker compose up -d（镜像内已包含前端，无需单独拷贝 web/ 目录）。',
      '- 生产环境用 systemd 托管，systemctl start unicorn；首次启动后打开工作台创建管理员。',
      '- 已有服务器升级时保留原数据库目录和环境文件，只替换二进制。',
      '- 管理端口只用于工作台；代理端口必须以“服务器节点”列表显示的实际端口为准。',
      '', '三、必须放行的端口',
      '- Web 工作台 8080（或你配置的其他端口）；只建议对白名单 IP 开放。',
      '- 共享代理 18792/TCP；独立代理只放行实际分配的 20000-20999/TCP 端口。',
      '- 服务器节点 TCP 端口：HTTP、SOCKS5、SOCKS5H 和 Clash 使用同一个实际端口。',
      '- Shadowsocks：按页面显示放行 SS TCP；启用 SS UDP 时再放行同端口 UDP。',
      '- 云安全组、ufw／firewalld、Docker/NAT 映射必须同时放行，端口号必须一致。',
      '- 出站至少允许 TCP 80/443 和 DNS TCP/UDP 53；SS UDP 还需允许出站 UDP。',
      '', '四、创建节点与导出',
      '- 管理员进入“服务器节点 → 创建服务器节点”，保存后记录列表中的实际端口、对外地址和用户名。',
      '- 点击“复制配置”，导出 HTTP、SOCKS5、SOCKS5H 或 Clash；不要手动改写协议、端口或认证。',
      '- 需要给其他电脑使用时，导出地址必须使用公网 IP／域名；订阅地址也必须使用公开的工作台域名。',
      '', '五、外部验收（必须从另一台网络执行）',
      '- 本机检查：ss -lntp | grep -E ":(PROXY_PORT|SS_PORT)\\b"；确认监听不是 127.0.0.1。',
      '- 端口检查：nc -vz PUBLIC_HOST PROXY_PORT；必须成功。',
      '- HTTP 验收：curl -fsS -x "http://USER:PASSWORD@PUBLIC_HOST:PROXY_PORT" https://api.ipify.org；必须返回出口 IP。',
      '- SOCKS5H 验收：curl -fsS --socks5-hostname USER:PASSWORD@PUBLIC_HOST:PROXY_PORT https://api.ipify.org；必须返回出口 IP。',
      '- Clash 验收：导入 Clash YAML／订阅，实际访问 HTTPS 并确认返回出口 IP；只看到订阅 HTTP 200 不算通过。',
      '- 通过条件：端口可达、认证成功、HTTPS 请求成功、返回地址是服务器出口；任一项失败都不能交付。',
      '', '当前已创建节点（以页面实际端口为准）',
      nodes || '暂无节点；创建节点后按列表中的实际端口配置安全组。',
      '', '六、升级与回滚',
      '- 升级前备份 unicorn.db；只替换二进制，不覆盖数据库目录和环境文件。',
      '- 升级后检查 systemctl status、端口监听和上述三种外部验收；失败时恢复上一版本并保留数据。',
      '', '安全要求：不要把真实密码写入日志、截图、命令历史或公共文档。'
    ].join('\n');
  }
  function serverDeploymentGuideModal() {
    const text = serverDeploymentGuideText();
    showModal('新服务器部署手册与验收标准','部署前按此清单准备服务器，部署后按验收命令逐项确认。',`<div class="server-deployment-guide"><div class="hint warning">${icon('alert')}<span>这份说明适用于以后新增服务器。创建节点后，必须以节点列表显示的实际端口为准配置云安全组和主机防火墙。</span></div><textarea id="server-deployment-guide-text" class="server-network-guide-text mono" readonly rows="18" aria-label="新服务器部署手册与验收标准">${esc(text)}</textarea><div class="server-network-guide-actions">${btn('复制部署说明','copy-server-deployment-guide','sm','copy')}<span class="caption">复制后可交给服务器运维或云厂商。</span></div></div>`,btn('关闭','close-modal')+btn('复制部署说明','copy-server-deployment-guide','primary','copy'),true);
  }
  function serverNetworkGuide(node) {
    const proxyPort = esc(node?.port || 'PORT');
    const ssPort = node?.ssEnabled ? esc(node.ssPort || 'SS_PORT') : '';
    const udpNote = node?.ssEnabled && node.ssUdp !== false ? `，UDP ${ssPort}` : '';
    return `<details class="server-network-guide" open><summary>${icon('globe')}公网放行与验证说明 <span>给其他服务器部署时按此配置 ${icon('down')}</span></summary><div class="server-network-guide-body"><div class="hint warning">${icon('alert')}<span>导出的地址只有在公网入口真正放行后才能使用。需要同时配置云安全组、主机防火墙和容器端口映射；仅看到本机监听或订阅返回 200 不代表外部可达。</span></div><div class="server-network-port-grid"><div><strong>必须入站</strong><code>TCP ${proxyPort}</code><small>HTTP / SOCKS5 / SOCKS5H / Clash</small></div>${node?.ssEnabled ? `<div><strong>SS 入站</strong><code>TCP ${ssPort}${udpNote}</code><small>Shadowsocks${node.ssUdp !== false ? ' + UDP' : ''}</small></div>` : ''}<div><strong>监听地址</strong><code>${esc(node?.listenHost || '0.0.0.0 / ::')}</code><small>不能只监听 127.0.0.1</small></div><div><strong>出站要求</strong><code>TCP 80/443 · DNS 53</code><small>按目标业务允许 TCP；SS UDP 还需出站 UDP</small></div></div><p class="caption">导出地址必须使用公网 IPv4、IPv6 或解析到本机的域名。WebUI 管理端口不等于代理端口；代理客户端只连接这里列出的端口。</p><textarea id="server-network-guide-text" class="server-network-guide-text mono" readonly rows="6" aria-label="服务器节点公网放行说明">${esc(serverNetworkGuideText(node))}</textarea><div class="server-network-guide-actions">${btn('复制放行说明','copy-server-network-guide','sm','copy')}<span class="caption">复制后交给服务器运维或云厂商配置安全组。</span></div></div></details>`;
  }
  async function serverNodeExportModal(id) {
    const node = state.serverNodes.find(item => item.id === id);
    if (!node) return;
    const families = [['ipv4','IPv4'],['ipv6','IPv6'],['hostname','域名']].filter(([family]) => node[family]);
    if (!families.length) return toast('请先编辑节点，填写至少一个接入 IP 或域名。',true);
    const formats = availableServerExportFormats(node);
    showModal('复制服务器节点',esc(node.name),`<div class="server-node-export" data-id="${esc(id)}"><div id="modal-error"></div><div class="form-row"><div class="form-field"><label for="server-export-family">接入地址</label><select id="server-export-family">${families.map(([family,label]) => `<option value="${family}">${label} · ${esc(node[family])}</option>`).join('')}</select></div><div class="form-field"><label for="server-export-format">配置格式</label><select id="server-export-format">${formats.map(([format,label]) => `<option value="${format}">${label}</option>`).join('')}</select></div></div><div class="server-export-credentials"><div><span>接入用户名</span><strong class="mono">${esc(node.endpointUsername)}</strong></div><div><span>接入密码</span><div class="server-secret"><input id="server-export-password" type="password" readonly aria-label="服务器节点接入密码" autocomplete="off" placeholder="正在读取">${iconBtn('显示接入密码','reveal-server-password','eye')}${iconBtn('复制接入密码','copy-server-password','copy')}</div></div></div><div class="form-field"><div class="server-export-heading"><label for="server-export-output">完整配置</label><label class="server-reveal"><input id="server-export-reveal" type="checkbox">显示完整配置</label></div><textarea id="server-export-output" class="mono code-block" readonly rows="4" aria-label="服务器节点完整配置" placeholder="正在生成配置…"></textarea><span class="help">复制时使用完整配置。SOCKS5h 支持远端 DNS，适合 curl 等工具。</span></div><div class="form-field"><label for="server-export-subscription">Clash 订阅地址</label><div class="server-secret server-subscription"><input id="server-export-subscription" type="password" readonly aria-label="服务器节点Clash订阅地址" autocomplete="off" placeholder="正在生成订阅地址">${iconBtn('显示订阅地址','reveal-server-subscription','eye')}${iconBtn('复制订阅地址','copy-server-subscription','copy')}</div><span class="help">长期有效；持有此链接即可导入节点。停用后停止接入，删除后链接失效。</span></div>${serverNetworkGuide(node)}</div>`,btn('关闭','close-modal')+btn('复制全部格式','copy-server-all','','download')+btn('复制当前配置','copy-server-config','primary','copy'),true);
    await updateServerExport();
  }

  function renderServerExportSecret() {
    if (!serverExportData) return;
    const output = modalRoot.querySelector('#server-export-output');
    if (!output) return;
    const secret = serverExportData.node?.endpointPassword || '';
    const ssSecret = serverExportData.node?.ssPassword || '';
    let text = serverExportData.text;
    if (!modalRoot.querySelector('#server-export-reveal').checked) {
      for (const value of [encodeURIComponent(secret), secret, ssSecret]) if (value) text = text.split(value).join('••••••••');
      if (modalRoot.querySelector('#server-export-format').value === 'clash') text = text.replace(/^(\s*password:\s*).*$/gm,'$1"••••••••"');
      if (modalRoot.querySelector('#server-export-format').value === 'ss' && ssSecret && text.startsWith('ss://')) text = 'ss://••••••••@服务器地址:端口';
    }
    output.value = text;
    modalRoot.querySelector('#server-export-password').value = secret;
    modalRoot.querySelector('#server-export-subscription').value = serverSubscriptionUrl();
  }

  // serverSubscriptionUrl returns the Clash subscription link of the
  // exported node. The export answer carries it as "subscription"; when it
  // is missing, the link is rebuilt from the node id, so that the field
  // never shows an "undefined" path.
  function serverSubscriptionUrl() {
    const path = serverExportData?.subscription || (serverExportData?.node?.id ? `/sub/${serverExportData.node.id}` : '');
    if (!path) return '';
    return new URL(path, window.location.origin).href;
  }

  async function updateServerExport() {
    const panel = modalRoot.querySelector('.server-node-export');
    if (!panel) return;
    const version = ++serverExportVersion;
    const family = panel.querySelector('#server-export-family').value;
    const format = panel.querySelector('#server-export-format').value;
    serverExportData = null;
    panel.querySelector('#server-export-output').value='正在生成配置…';
    modalRoot.querySelectorAll('[data-action^="copy-server-"]').forEach(button => { button.disabled=true; });
    try {
      const data = await api(`/admin/server-nodes/${encodeURIComponent(panel.dataset.id)}/export?family=${encodeURIComponent(family)}&format=${encodeURIComponent(format)}`);
      if (version !== serverExportVersion || !panel.isConnected) return;
      serverExportData = data;
      renderServerExportSecret();
      modalRoot.querySelectorAll('[data-action^="copy-server-"]').forEach(button => { button.disabled=false; });
    } catch(error) { if (version === serverExportVersion) formError(error); }
  }

  async function copyServerAll(button) {
    const panel = modalRoot.querySelector('.server-node-export');
    if (!panel || !serverExportData) return;
    const family = panel.querySelector('#server-export-family').value;
    const id = panel.dataset.id;
    const version = serverExportVersion;
    button.disabled=true;
    try {
      const node = state.serverNodes.find(item => item.id === id);
      const samples = await Promise.all(availableServerExportFormats(node).map(async ([format,label]) => {
        const result = await api(`/admin/server-nodes/${encodeURIComponent(id)}/export?family=${encodeURIComponent(family)}&format=${encodeURIComponent(format)}`);
        return `# ${label}\n${result.text}`;
      }));
      if (version === serverExportVersion && panel.isConnected) await clipboard(samples.join('\n\n'),'已复制全部格式的节点配置');
    } catch(error) { formError(error); }
    finally { if (button.isConnected) button.disabled=false; }
  }

  function subscriptionItems() {
    const query = state.subscriptionSearch.toLowerCase().trim();
    return state.subscriptions.filter(s => state.subscriptionMatches ? state.subscriptionMatches.includes(s.id) : !query || `${s.name} ${s.urlDisplay || ''}`.toLowerCase().includes(query));
  }

  function renderSubscriptionList() {
    const target = modalRoot.querySelector('#subscription-list');
    if (!target) return;
    const items = subscriptionItems();
    target.innerHTML = items.length ? items.map(s => `<div class="subscription-row"><div class="subscription-symbol">${icon('globe')}</div><div class="subscription-info"><strong title="${esc(s.name)}">${esc(s.name)}</strong><span class="mono" title="${esc(s.urlDisplay || '')}">${esc(s.urlDisplay || (s.kind === 'legacy' ? '历史节点 · 可重新导入原订阅关联来源' : '配置文件或文本导入'))}</span></div><span class="badge purple">${num(s.nodeCount)} 节点</span><div class="row-actions">${iconBtn('查看此订阅的节点','filter-subscription','search',s.id)}${iconBtn('重命名订阅','rename-subscription','edit',s.id)}${iconBtn('删除订阅及所属节点','delete-subscription','delete',s.id,'danger')}</div></div>`).join('') : `<div class="subscription-empty">${icon('search')}<strong>${state.subscriptions.length ? '没有匹配的订阅' : '尚未导入订阅'}</strong><p>${state.subscriptions.length ? '可搜索名称、脱敏地址，或粘贴完整订阅地址。' : '导入后可以按来源筛选、查看和删除节点。'}</p></div>`;
    const count = modalRoot.querySelector('#subscription-count');
    if (count) count.textContent = `${num(items.length)} 个订阅`;
  }

  function subscriptionsModal() {
    state.subscriptionSearch = ''; state.subscriptionMatches = null; sourceSearchVersion++;
    showModal('管理订阅','按来源管理节点，多个订阅中的重复节点会自动合并。',`<div class="subscription-toolbar"><div class="search-box">${icon('search')}<input id="subscription-search" type="search" placeholder="搜索名称或粘贴订阅地址" aria-label="搜索订阅名称或地址"></div><span id="subscription-count"></span></div><div id="subscription-list" class="subscription-list"></div><div class="subscription-note">${icon('shield')}<span>地址会隐藏凭据。删除订阅时，其他订阅仍在使用的重复节点会保留，已建立的连接继续传输。</span></div>`,btn('关闭','close-modal')+btn('导入订阅','import-bridges','primary','plus'),true);
    renderSubscriptionList();
  }

  function invitationItems() {
    const query = state.invitationSearch.trim().toLowerCase();
    return state.invitations.filter(item => !query || `${durationLabel(item.durationSeconds)} ${item.codeHint || ''}`.toLowerCase().includes(query));
  }

  async function invitationsModal(reset = true) {
    const actorId = state.user?.id;
    const version = ++invitationVersion;
    try {
      const result = await api('/admin/invitations');
      if (version !== invitationVersion || state.user?.id !== actorId) return;
      state.invitations = result.items;
    } catch (error) { if(state.user?.id===actorId)toast(error.message,true); return; }
    if (reset) { state.invitationSearch = ''; state.invitationPageIndex = 1; }
    const render = () => {
      const target = modalRoot.querySelector('#invitation-list');
      if (!target) return;
      const items = invitationItems();
      const pageCount = Math.max(1, Math.ceil(items.length / pageSize));
      state.invitationPageIndex = Math.min(state.invitationPageIndex, pageCount);
      const page = items.slice((state.invitationPageIndex - 1) * pageSize, state.invitationPageIndex * pageSize);
      target.innerHTML = page.length ? page.map(item => `<div class="invitation-row" data-invitation-id="${esc(item.id)}"><div class="invitation-symbol">${icon('key')}</div><div class="invitation-info"><strong>${esc(durationLabel(item.durationSeconds))}使用时长</strong><span class="mono">${esc(item.codeHint || '••••••••')}</span><small>创建于 ${esc(fullDate(item.createdAt))} · 尚未使用，不计时</small></div><span class="badge ${item.enabled ? 'success' : ''}">${item.enabled ? '待使用' : '已停用'}</span><div class="row-actions">${iconBtn('复制激活码','copy-invitation','copy',item.id)}${iconBtn(item.enabled ? '停用激活码' : '启用激活码','toggle-invitation-record',item.enabled ? 'power' : 'check',item.id)}${iconBtn('删除激活码','delete-invitation','delete',item.id,'danger')}</div></div>`).join('') : `<div class="subscription-empty">${icon('key')}<strong>${state.invitations.length ? '没有匹配的激活码' : '还没有待使用的激活码'}</strong><p>未使用的激活码一直保留，使用后自动从列表移除。</p></div>`;
      const count = modalRoot.querySelector('#invitation-count'); if (count) count.textContent = `${num(items.length)} 个未使用激活码`;
      const pager = modalRoot.querySelector('#invitation-pagination'); if (pager) pager.innerHTML = `${btn('上一页','previous-invitation-page','sm','',state.invitationPageIndex <= 1 ? 'disabled' : '')}<span>${state.invitationPageIndex} / ${pageCount}</span>${btn('下一页','next-invitation-page','sm','',state.invitationPageIndex >= pageCount ? 'disabled' : '')}`;
    };
    showModal('激活码管理','未使用不计时，使用后绑定到账户并从列表移除。',`<div class="invitation-toolbar"><div class="search-box">${icon('search')}<input id="invitation-search" type="search" placeholder="搜索时长或激活码提示" aria-label="搜索激活码"></div><span id="invitation-count"></span></div><div id="invitation-list" class="invitation-list"></div><div id="invitation-pagination" class="pagination invitation-pagination"></div><div class="subscription-note">${icon('shield')}<span>每个激活码只能使用一次。永久指账户有效期；删除未使用的码不影响已激活账户。</span></div>`,btn('关闭','close-modal')+btn('新建激活码','create-invitation','primary','plus'),true);
    render();
    modalRoot.querySelector('#invitation-search').addEventListener('input', event => { state.invitationSearch = event.target.value; state.invitationPageIndex = 1; render(); });
  }

  async function invitationMutation(task, message) {
    if (modalRoot.dataset.busy === 'true') return;
    const actorId = state.user?.id;
    modalBusy(true);
    try {
      await task();
      requireBatchAccount(actorId);
      // The busy mark is released before the account is compared, so that a
      // modal can never stay locked.
      modalBusy(false);
      if (state.user?.id !== actorId) return;
      if (message) toast(message);
      await invitationsModal(false);
      if (state.user?.id === actorId) await loadPage(true);
    } catch (error) {
      modalBusy(false);
      if (state.user?.id === actorId) formError(error);
    }
  }

  function invitationForm() {
    showModal('新建激活码','只需设置数量和时长，激活码自动生成。', `<form id="invitation-form"><div id="modal-error"></div><div class="form-row"><div class="form-field"><label for="invitation-quantity">生成数量</label><input id="invitation-quantity" name="quantity" type="number" min="1" max="1000" step="1" value="1" required><span class="help">一次最多生成 1,000 个。</span></div><div class="form-field"><label for="invitation-duration">使用时长</label><select id="invitation-duration" name="duration"><option value="604800">7 天</option><option value="2592000">30 天</option><option value="7776000">90 天</option><option value="permanent">永久</option><option value="custom">自定义</option></select><span class="help">从首次使用时开始计算。</span></div></div><div id="invitation-custom-duration" class="form-row" hidden><div class="form-field"><label for="invitation-duration-value">自定义时长</label><input id="invitation-duration-value" name="durationValue" type="number" min="1" max="3650" step="1" value="1" disabled></div><div class="form-field"><label for="invitation-duration-unit">时长单位</label><select id="invitation-duration-unit" name="durationUnit" disabled><option value="86400">天</option><option value="3600">小时</option><option value="60">分钟</option></select></div></div><div class="hint">${icon('key')}<span>未使用不计时；使用后从列表移除。未到期补时长会叠加，到期后从续期时重新计算。永久激活码同样只能使用一次。</span></div></form>`,btn('取消','manage-invitations')+`<button type="submit" form="invitation-form" class="btn primary">${icon('plus')}创建激活码</button>`);
  }

  async function copyInvitation(id) {
    const actorId=state.user?.id;
    try { const data = await api(`/admin/invitations/${encodeURIComponent(id)}/code`); if(state.user?.id===actorId)await clipboard(data.code, '激活码已复制'); } catch (error) { if(state.user?.id===actorId)toast(error.message, true); }
  }

  function deleteInvitationModal(id) {
    const item = state.invitations.find(entry => entry.id === id); if (!item) return;
    confirmModal('删除这个激活码？', `这个尚未使用的 ${esc(durationLabel(item.durationSeconds))}激活码将不能再使用，已激活账户的期限和数据不受影响。`, 'confirm-delete-invitation', '删除激活码', true);
    modalRoot.dataset.invitationId = id;
  }

  function renameSubscriptionModal(id) {
    const source = state.subscriptions.find(s => s.id === id);
    if (!source) return;
    showModal('重命名订阅','给订阅一个容易辨认的名称，筛选和节点列表会同步更新。',`<form id="rename-subscription-form" data-id="${esc(id)}"><div id="modal-error"></div><div class="form-field"><label for="subscription-name">订阅名称</label><input id="subscription-name" name="name" value="${esc(source.name)}" maxlength="100" required></div><p class="caption mono">${esc(source.urlDisplay || '配置导入')}</p></form>`,btn('取消','manage-subscriptions')+'<button type="submit" form="rename-subscription-form" class="btn primary">'+icon('check')+'保存名称</button>');
  }

  function deleteSubscriptionModal(id) {
    const source = state.subscriptions.find(s => s.id === id);
    if (!source) return;
    const nodes = state.bridges.filter(b => (b.subscriptionIds || (b.subscriptions || []).map(s => s.id)).includes(id));
    const retained = nodes.filter(b => (b.subscriptionIds || (b.subscriptions || []).map(s => s.id)).length > 1).length;
    confirmModal('删除这个订阅？',`将删除订阅“${esc(source.name)}”，并移除仅属于它的 ${num(nodes.length - retained)} 个节点。${retained ? `另外 ${num(retained)} 个重复节点仍属于其他订阅，会继续保留。` : ''}<br><br>受影响的节点将不再承接新连接；已建立的连接继续传输。当前中转或候选被删除时，需要重新选择可用节点。`,'confirm-delete-subscription','删除订阅',true);
    modalRoot.dataset.subscriptionId = id;
  }

  function bridgeMoreModal(id) {
    const node = state.bridges.find(b => b.id === id);
    if (!node) return;
    const option = (label, detail, action, glyph, danger = false) => `<button type="button" class="proxy-option ${danger ? 'danger' : ''}" data-action="${action}" data-id="${esc(id)}"><span class="proxy-option-icon">${icon(glyph)}</span><span><strong>${label}</strong><small>${detail}</small></span>${icon('chevron')}</button>`;
    showModal('节点操作',esc(node.name),`<div class="proxy-option-list">${node.enabled ? option('固定使用该节点','仅新连接改用此节点，现有连接保持不变。','default-bridge','check') : ''}${option('编辑节点名称','设置容易辨认的节点名称。','edit-bridge','edit')}${option(node.enabled ? '停用节点' : '启用节点',node.enabled ? '停止承接新连接，保留节点记录。' : '恢复此节点的接入。','toggle-bridge','power')}${option('删除节点','从所有订阅来源与优选候选中移除，现有连接继续传输。','delete-bridge','delete',true)}</div>`,btn('关闭','close-modal'));
  }

  function importModal(bridge = false) {
    const formats = [
      ['地址在前', '地址:端口:用户名:密码'],
      ['账户在前', '用户名:密码@地址:端口'],
      ['地址与账户分组', '地址:端口@用户名:密码'],
      ['指定代理协议', '协议://用户名:密码@地址:端口'],
    ];
    const formatGuide = `<div class="format-guide">${formats.map(([name, sample], index) => `<div class="format-example"><span><b>0${index + 1}</b>${name}</span><code>${sample}</code></div>`).join('')}</div><div class="hint import-hint">${icon('bolt')}<span>不带协议的地址，会在检测时自动识别。带协议支持 <strong>http://</strong>、<strong>https://</strong> 和 <strong>socks5://</strong>。<br>导入默认生成共享入口，每条独立账密，不占用独立端口，也不需要填写使用时长。</span></div>`;
    const placeholder = bridge ? 'proxies:\n  - name: 香港中转\n    type: socks5\n    server: relay.example.com\n    port: 1080' : 'proxy.example.com:1080:username:password\nusername:password@proxy.example.com:1080\nproxy.example.com:1080@username:password\nsocks5://username:password@proxy.example.com:1080\nhttp://username:password@proxy.example.com:8080\nhttps://username:password@proxy.example.com:8443';
    showModal(bridge ? '导入境外节点' : '导入代理',bridge ? '导入 Clash 格式配置，或者粘贴订阅地址。' : '四种常用格式，混合粘贴也能识别。',`<form id="${bridge ? 'bridge-import-form' : 'proxy-import-form'}"><div id="modal-error"></div>${bridge ? `<div class="form-field"><label for="subscription-url">订阅地址</label><input id="subscription-url" name="url" type="url" placeholder="https://example.com/subscription"><span class="help">填写订阅地址，或在下方粘贴配置。任选一种方式即可。</span></div>` : `<div class="form-field"><label for="import-name">批次名称 <span class="muted">（可选）</span></label><input id="import-name" name="name" placeholder="例如：我的香港代理" maxlength="100"></div>${formatGuide}`}<label class="drop-zone" for="import-file">${icon('upload')}<strong>点击选择文件，或将文件拖到这里</strong><small>${bridge ? '支持 YAML / YML / TXT 配置文件' : '支持 TXT / CSV 文本文件'} · 最多 2 MB</small><input id="import-file" type="file" accept="${bridge ? '.txt,.yaml,.yml' : '.txt,.csv'}" hidden></label><div class="form-field"><label for="import-text">${bridge ? '节点配置' : '代理列表'} <span id="import-line-count" class="caption"></span></label><textarea id="import-text" name="text" class="mono" rows="7" ${bridge ? '' : 'required'} placeholder="${placeholder}"></textarea><span class="help">${bridge ? '导入后请选择默认中转。停止共享核心后中转节点不可用。' : '一行一条，可混合使用以上格式。完成链路检测后，协议与出口会显示在代理列表中。'}</span></div></form>`,btn('取消','close-modal')+'<button type="submit" form="'+(bridge ? 'bridge-import-form' : 'proxy-import-form')+'" class="btn primary">'+icon('plus')+'开始导入</button>',true);
    if (bridge) modalRoot.querySelector('#modal-error').insertAdjacentHTML('afterend', '<div class="form-field"><label for="import-source-name">订阅名称 <span class="muted">（可选）</span></label><input id="import-source-name" name="name" placeholder="例如：主机场 · 香港中转" maxlength="100"><span class="help">保存来源后，可按名称或订阅地址筛选和整体删除。</span></div>');
    const dropZone = modalRoot.querySelector('.drop-zone');
    dropZone.addEventListener('dragover', e => { e.preventDefault(); dropZone.style.background = '#f0eafa'; });
    dropZone.addEventListener('dragleave', () => { dropZone.style.background = ''; });
    dropZone.addEventListener('drop', e => { e.preventDefault(); dropZone.style.background = ''; if (e.dataTransfer.files[0]) readImportFile(e.dataTransfer.files[0]); });
  }
  async function readImportFile(file) {
    if (file.size > 2 * 1024 * 1024) return formError(new Error('文件超过 2 MB，请分批导入。'));
    try { const text = await file.text(); const field = modalRoot.querySelector('#import-text'); if (field) { field.value = text; updateLineCount(); } } catch { formError(new Error('无法读取文件，请重新选择。')); }
  }
  function updateLineCount() {
    const field = modalRoot.querySelector('#import-text'); const count = modalRoot.querySelector('#import-line-count');
    if (field && count) count.textContent = field.value.trim() ? `· ${field.value.split(/\r?\n/).filter(l=>l.trim()).length} 行` : '';
  }
  function confirmModal(title, detail, action, label = '确认', danger = false) {
    showModal(title,'请确认这次操作。',`<p class="muted" style="font-size:12px;line-height:2">${detail}</p><div id="modal-error" style="margin-top:15px"></div>`,btn('取消','close-modal')+btn(label,action,danger ? 'danger' : 'primary'));
  }

  async function exportModal() {
    const ids = [...state.selected];
    if (ids.length > 1000) return toast('每次最多导出 1,000 条代理，请分批选择。',true);
    const records = ids.length ? state.proxies.filter(p=>state.selected.has(p.id)) : state.proxies.filter(p=>p.enabled);
    if (records.length > 1000) return toast('每次最多导出 1,000 条代理，请选择需要导出的批次。',true);
    if (!records.length) return toast(state.proxies.length ? '没有可导出的启用代理，请先启用需要使用的代理。' : '请先导入代理。', true);
    if (ids.length && records.some(p=>!p.enabled)) return toast('所选代理包含已停用记录，请先启用或取消选择。', true);
    showModal('导出代理入口',ids.length ? `导出选中的 ${ids.length} 条代理。` : '导出当前列表中的已启用代理。',`<div class="form-field"><label for="export-format">输出格式</label><select id="export-format"><option value="url">协议://用户名:密码@地址:端口</option><option value="text">地址:端口:用户名:密码</option><option value="userpass">用户名:密码@地址:端口</option><option value="hostpass">地址:端口@用户名:密码</option></select></div><div class="form-row"><div class="form-field"><label for="export-protocol">入口协议</label><select id="export-protocol"><option value="http">HTTP</option><option value="socks5">SOCKS5</option><option value="socks5h">SOCKS5H · 远端 DNS</option></select></div><div class="form-field"><label for="export-mode">接入方式</label><select id="export-mode"><option value="shared">共享端口 · 推荐</option><option value="individual">独立端口 · 按需申请</option></select></div></div><div id="modal-error"></div><div class="hint" style="margin-bottom:17px">${icon('lock')}<span>导出内容包含接入凭据，请妥善保存。<span id="export-protocol-hint">已选择 HTTP 入口。</span>每个入口仍然对应自己的原代理。</span></div><div id="export-mode-hint" class="export-mode-hint">共享一个端口，每条代理通过独立账密区分；不占用独立端口。</div><textarea id="export-output" class="code-block mono" readonly aria-label="可复制的完整代理配置" rows="7">正在获取完整配置…</textarea><p id="export-count" class="caption" style="margin-top:10px"></p>`,btn('关闭','close-modal')+btn('下载文件','download-export','','download')+btn('复制全部','copy-export','primary','copy'),true);
    modalRoot.dataset.exportIds = records.map(p=>p.id).join(',');
    await updateExport();
  }
  async function updateExport() {
    const field = modalRoot.querySelector('#export-output');
    if (!field) return;
    const format = modalRoot.querySelector('#export-format').value;
    const protocol = modalRoot.querySelector('#export-protocol').value;
    const mode = modalRoot.querySelector('#export-mode').value;
    const protocolText = ({http:'HTTP',socks5:'SOCKS5',socks5h:'SOCKS5H'})[protocol];
    modalRoot.querySelector('#export-protocol-hint').textContent = format === 'url' ? `已选择 ${protocolText} 入口。` : `请在使用软件中选择 ${protocolText} 协议。`;
    const idleMinutes = state.dashboard.individualPortIdleMinutes ?? state.settings.individualPortIdleMinutes;
    modalRoot.querySelector('#export-mode-hint').textContent = mode === 'shared' ? '共享一个端口，每条代理通过独立账密区分；不占用独立端口。' : `将为所选代理申请或续租独立端口。未固定的端口空闲${idleMinutes ? ` ${num(idleMinutes)} 分钟` : '达到管理员设置的时长'}后回收；活跃连接与固定端口不回收。`;
    modalRoot.querySelector('#modal-error').innerHTML = '';
    const ids = modalRoot.dataset.exportIds;
    const requestId = String(Number(modalRoot.dataset.exportRequest || 0) + 1);
    modalRoot.dataset.exportRequest = requestId;
    field.value = '正在获取完整配置…';
    modalRoot.querySelectorAll('[data-action="copy-export"],[data-action="download-export"]').forEach(b=>b.disabled=true);
    try {
      const scope = state.scope === 'all' && admin() ? '&scope=all' : '';
      const data = await api(`/proxies/export?format=${format}&protocol=${protocol}&mode=${mode}${scope}&ids=${encodeURIComponent(ids)}`);
      if (!field.isConnected || modalRoot.dataset.exportRequest !== requestId) return;
      field.value = data.text;
      modalRoot.querySelector('#export-count').textContent = `已生成 ${data.count} 条 ${protocolText} ${mode === 'shared' ? '共享端口' : '独立端口'}配置。`;
      modalRoot.querySelectorAll('[data-action="copy-export"],[data-action="download-export"]').forEach(b=>b.disabled=false);
      if (mode === 'individual') await loadPage(true);
    } catch (error) { if (field.isConnected && modalRoot.dataset.exportRequest === requestId) { field.value = ''; formError(error); } }
  }

  function addBridgeModal() {
    showModal('添加境外中转','填写一个可用的境外 HTTP、HTTPS 或 SOCKS5 节点。',`<form id="bridge-form"><div id="modal-error"></div><div class="form-field"><label for="bridge-name">节点名称</label><input id="bridge-name" name="name" required placeholder="例如：香港固定出口" maxlength="100"></div><div class="form-row"><div class="form-field"><label for="bridge-type">协议</label><select id="bridge-type" name="type"><option value="socks5">SOCKS5</option><option value="http">HTTP</option><option value="https">HTTPS</option></select></div><div class="form-field"><label for="bridge-port">端口</label><input id="bridge-port" name="port" type="number" min="1" max="65535" required placeholder="1080"></div></div><div class="form-field"><label for="bridge-server">服务器地址</label><input id="bridge-server" name="server" required placeholder="relay.example.com"></div><div class="form-row"><div class="form-field"><label for="bridge-username">用户名 <span class="muted">（可选）</span></label><input id="bridge-username" name="username" autocomplete="off"></div><div class="form-field"><label for="bridge-password">密码 <span class="muted">（可选）</span></label><input id="bridge-password" name="password" type="password" autocomplete="new-password"></div></div><div class="hint">${icon('globe')}<span>请确认此节点位于香港或原代理允许的境外地区。HTTPS 节点通过加密连接接入，需使用有效证书。</span></div></form>`,btn('取消','close-modal')+'<button type="submit" form="bridge-form" class="btn primary">'+icon('plus')+'添加节点</button>');
  }

  function editRecordModal(id, bridge = false) {
    const record = (bridge ? state.bridges : state.proxies).find(p=>p.id===id);
    if (!record) return;
    showModal(bridge ? '编辑节点' : '编辑代理','为它起一个容易辨认的名称。',`<form id="edit-record-form" data-id="${esc(id)}" data-kind="${bridge ? 'bridge' : 'proxy'}"><div id="modal-error"></div><div class="form-field"><label for="record-name">名称</label><input id="record-name" name="name" value="${esc(record.name)}" maxlength="100" required></div><p class="caption">${bridge ? '中转节点' : '原代理'}：${esc(record.server)}:${esc(record.port)}</p></form>`,btn('取消','close-modal')+'<button type="submit" form="edit-record-form" class="btn primary">'+icon('check')+'保存名称</button>');
  }

  function proxyMoreModal(id) {
    const proxy = state.proxies.find(item => item.id === id);
    if (!proxy) return;
    const option = (label, description, action, glyph, danger = false) => `<button type="button" class="proxy-option ${danger ? 'danger' : ''}" data-action="${action}" data-id="${esc(id)}"><span class="proxy-option-icon">${icon(glyph)}</span><span><strong>${label}</strong><small>${description}</small></span>${icon('chevron')}</button>`;
    showModal('代理操作',esc(proxy.name),`<div class="proxy-option-list">${option('编辑代理名称','设置容易辨认的名称。','edit-proxy','edit')}${option(proxy.enabled ? '停用代理' : '启用代理',proxy.enabled ? '暂停接入，保留原代理和凭据。' : '恢复这条代理的接入。','toggle-proxy','power')}${option('更新接入凭据','签发新的接入账密，旧账密随即失效。','rotate-proxy','key')}${option('删除代理','移除原代理与所有转发入口。','delete-proxy','delete',true)}</div>`,btn('关闭','close-modal'));
  }

  function proxyPortModal(id) {
    const proxy = state.proxies.find(item => item.id === id);
    if (!proxy) return;
    const mode = endpointMode(proxy);
    const host = state.dashboard.publicHost || window.location.hostname;
    const sharedPort = state.dashboard.sharedPort || state.settings.proxySharedPort;
    const idleMinutes = state.dashboard.individualPortIdleMinutes ?? state.settings.individualPortIdleMinutes;
    const idleLabel = idleMinutes ? `${num(idleMinutes)} 分钟` : '管理员设定的时长';
    const lastUsed = proxy.portLastUsedAt || proxy.portAllocatedAt;
    const conflicted = portConflict(proxy);
    const portError = proxy.portError ? `<div class="hint warning section-gap">${icon('alert')}<span>${esc(humanError(proxy.portError))}</span></div>` : '';
    const footerActions = proxy.localPort ? btn('释放独立端口','release-proxy-port','danger','','data-id="'+esc(id)+'"') + btn(mode === 'pinned' ? '允许空闲回收' : '固定端口',mode === 'pinned' ? 'unpin-proxy-port' : 'pin-proxy-port','primary',mode === 'pinned' ? 'refresh' : 'lock','data-id="'+esc(id)+'"') : btn('申请独立端口','acquire-proxy-port','primary','plus','data-id="'+esc(id)+'"');
    showModal('端口设置',esc(proxy.name),`<div id="modal-error"></div><div class="port-summary"><span class="port-summary-icon">${icon('proxy')}</span><div><span class="badge ${conflicted ? 'error' : endpointModeClass(proxy)}">${conflicted ? '独立端口冲突' : endpointModeLabel(proxy)}</span><h3 class="mono">${esc(host)}:${esc(sharedPort || '—')}</h3><p>共享入口 · 每条代理独立账密，不会混用原代理。</p></div></div><div class="hint section-gap">${icon('shield')}<span>共享入口长期保留，不需要设置使用时长，也不占用独立端口。独立端口回收后，共享入口与原代理数据仍可使用。</span></div>${portError}${proxy.localPort ? `<div class="port-detail"><div class="info-line"><span>${conflicted ? '保留的端口预约' : '独立入口'}</span><strong class="mono">${esc(host)}:${esc(proxy.localPort)}</strong></div><div class="info-line"><span>回收方式</span><strong>${mode === 'pinned' ? '固定保留，不自动回收' : `空闲 ${idleLabel} 后回收`}</strong></div><div class="info-line"><span>最近使用或续租</span><strong>${lastUsed ? date(lastUsed) : '—'}</strong></div></div><p class="caption port-note">${mode === 'pinned' ? '需要长期保持端口不变时使用固定模式。原有独立端口已固定保留，避免影响其他软件中的配置。' : '实际使用或导出独立入口会续租；正在使用的连接不会被回收。回收后需要重新申请和导出独立入口。'}</p>` : `<label class="port-pin-choice"><input type="checkbox" id="port-acquire-pinned"><span><strong>固定端口，长期保持不变</strong><small>默认空闲 ${idleLabel} 后回收；有活跃连接时不回收。</small></span></label>${proxy.portReleasedAt ? `<p class="caption port-note">上次回收：${date(proxy.portReleasedAt)}。旧独立入口已失效，重新申请后请更新使用软件。</p>` : ''}`}`,btn('关闭','close-modal')+footerActions);
  }

  async function portMutation(id, action, options = {}) {
    const labels = {allocate:'独立端口已申请，请复制或导出新的入口',pin:'端口已固定，不再自动回收',renew:'已开启空闲回收，现有连接不会被中断',release:'独立端口已释放，共享入口保持可用'};
    await modalMutation(() => api(`/proxies/${encodeURIComponent(id)}/port`,{method:'POST',body:{action,...options}}),labels[action]);
  }

  async function copyProxy(button, mode = 'shared') {
    button.disabled = true;
    try {
      const scope = state.scope === 'all' && admin() ? '&scope=all' : '';
      const data = await api(`/proxies/export?format=url&mode=${mode}${scope}&ids=${encodeURIComponent(button.dataset.id)}`);
      if (!data.text) throw new Error('此代理尚未生成可用入口。');
      await clipboard(data.text);
      if (mode === 'individual') await loadPage(true);
    } catch (error) { toast(error.message,true); }
    finally { if (button.isConnected) button.disabled = false; }
  }

  async function editUserModal(id) {
    const user = state.users.find(u=>u.id===id);
    if (!user || id === state.user.id) return;
    showModal('调整账户权限',`${esc(user.name)} · ${esc(user.email)}`,`<form id="edit-user-form" data-id="${esc(id)}"><div id="modal-error"></div><div class="form-field"><label for="user-role">账户角色</label><select name="role" id="user-role"><option value="user" ${user.role==='user' ? 'selected' : ''}>普通用户</option><option value="admin" ${user.role==='admin' ? 'selected' : ''}>管理员</option></select></div><div class="toggle-row"><div><strong>允许账户登录和接入</strong><small>停用会阻止该账户的代理连接。</small></div><label class="switch"><input type="checkbox" name="enabled" aria-label="启用账户" ${user.enabled ? 'checked' : ''}></label></div><div class="hint">${icon('shield')}<span>管理员可以管理所有用户、代理、中转节点与系统设置。请仅授予可信任的账户。</span></div></form>`,btn('取消','close-modal')+'<button type="submit" form="edit-user-form" class="btn primary">'+icon('check')+'保存权限</button>');
    modalRoot.querySelector('.toggle-row').insertAdjacentHTML('beforebegin',`<div class="activation-summary"><span>当前使用期限</span><strong>${esc(accessLabel(user))}</strong>${user.accessExpiresAt ? `<small>${esc(expiryDate(user.accessExpiresAt))} 到期</small>` : ''}</div>`);
  }

  function activationModal(id = '') {
    const user = id ? state.users.find(item => item.id === id) : state.user;
    if (!user || user.role !== 'user' || !user.enabled || user.accessPermanent) return;
    showModal('补充使用时长',id ? `${esc(user.name)} · ${esc(user.email)}` : '使用一个新的激活码，为当前账户续期。',`<form id="activation-form" data-user-id="${esc(id)}"><div id="modal-error"></div><div class="activation-summary"><span>当前使用期限</span><strong>${esc(accessLabel(user))}</strong>${user.accessExpiresAt ? `<small>${esc(expiryDate(user.accessExpiresAt))} 到期</small>` : ''}</div><div class="form-field"><label for="activation-code">新激活码</label><div class="password-wrap"><input id="activation-code" name="invitationCode" type="password" required maxlength="128" autocomplete="off" placeholder="请输入一个未使用的激活码">${iconBtn('显示或隐藏新激活码','toggle-activation-code','eye')}</div><span class="help">未到期会在原到期时间后叠加；已到期从本次续期开始计算。永久激活码将账户转为永久有效。</span></div></form>`,btn('取消','close-modal')+`<button type="submit" form="activation-form" class="btn primary">${icon('check')}确认补充</button>`);
  }

  async function mutation(button, task, message = '') {
    if (state.busy) return;
    const actorId = state.user?.id;
    state.busy = true;
    if (button) { button.disabled = true; button.classList.add('is-loading'); button.setAttribute('aria-busy','true'); }
    try { await task(); if(state.user?.id!==actorId)return false; if (message) toast(message); await loadPage(true); return true; }
    catch (error) { if(state.user?.id===actorId)toast(error.message, true); return false; }
    finally {
      // The busy flag is always released, even when the account changed in
      // the meantime; otherwise every later action would be refused.
      state.busy = false;
      // Only the button of the account that started the action is restored,
      // and only the page of that account is redrawn.
      if (state.user?.id !== actorId) return;
      if (button?.isConnected) { button.disabled = false; button.classList.remove('is-loading'); button.removeAttribute('aria-busy'); }
      if (state.user && state.page === 'bridges') renderBridgePage();
      else if (state.user && ['proxies','servers','users'].includes(state.page)) renderPage();
    }
  }
  async function modalMutation(task, message) {
    const actorId = state.user?.id;
    modalBusy(true);
    try {
      const result = await task();
      // The busy flag is released before the account is compared, so that a
      // modal can never stay locked.
      modalBusy(false);
      if (state.user?.id !== actorId) return;
      closeModal();
      if (message) toast(typeof message === 'function' ? message(result) : message);
      await loadPage(true);
    } catch (error) {
      modalBusy(false);
      if (state.user?.id !== actorId) return;
      formError(error);
      await loadPage(true);
    }
  }

  function hongKongCandidates() {
    return state.bridges.filter(b => b.enabled && /香港|hong\s*kong|\bHK\b/i.test(b.name)).slice(0, 50).map(b => b.id);
  }

  async function updateRelayCandidates(button, ids) {
    if (ids.length > 50) { toast('最多选择 50 个候选节点，请取消部分选择。', true); return false; }
    const body = {relayCandidateIds: ids};
    if (!ids.length && state.settings.relayMode === 'auto') { body.relayMode = 'manual'; body.defaultBridgeId = null; }
    return mutation(button, () => api('/admin/settings', {method: 'PATCH', body}), ids.length ? '候选节点已保存，现有连接保持原节点' : '候选已清空，请选择固定中转；现有连接未受影响');
  }

  async function selectedCandidates(button, add) {
    const selected = new Set(state.bridgeSelected);
    if (!selected.size) return;
    const ids = new Set(state.settings.relayCandidateIds || []);
    if (add) {
      const enabled = state.bridges.filter(b => b.enabled && selected.has(b.id));
      enabled.forEach(b => ids.add(b.id));
      if (!enabled.length) return toast('所选节点均已停用，请先启用节点。', true);
      if (enabled.length < selected.size) toast(`跳过 ${selected.size - enabled.length} 个已停用节点`);
    } else selected.forEach(id => ids.delete(id));
    await updateRelayCandidates(button, [...ids]);
  }

  async function checkBridges(ids) {
    if (state.busy) return;
    const available = new Set(state.bridges.filter(b => b.enabled).map(b => b.id));
    const selected = [...new Set(ids)].filter(id => available.has(id));
    if (!selected.length) return toast('请选择至少一个已启用节点。', true);
    if (selected.length > 1000) return toast('每次最多测速 1,000 个节点，请分批选择。', true);
    if (selected.length < ids.length) toast('已跳过停用的节点');
    const scope = state.bridgeCheckScope;
    const run = startBatchCheck('bridges', selected);
    const counts = {node:{total:0,success:0},chain:{total:0,success:0}};
    try {
      await checkPool(run, 8, (id, signal) => selected.length === 1 ? api(`/admin/bridges/${encodeURIComponent(id)}/check`, {method:'POST',body:{scope},signal,timeoutMs:20000}) : api('/admin/bridges/check', {method:'POST',body:{ids:[id],scope},signal,timeoutMs:20000}), (id, health) => {
        const bridge = state.bridges.find(b => b.id === id);
        // The answer carries the health word, the boolean and the scope; the
        // node keeps them all, so that the table and the filter read the
        // same values.
        const healthy = applyBridgeHealth(bridge, health);
        const resultScope = (health.checkScope || health.healthScope) === 'node' ? 'node' : 'chain';
        counts[resultScope].total++;
        if (healthy === true) counts[resultScope].success++;
      });
      if (!ownsBatchCheck(run)) return;
      if (run.cancelled) return toast(`测速已停止，已处理 ${run.done}/${run.total} 个节点`, true);
      const summary = [['node','节点直连'],['chain','完整链路']].filter(([scope]) => counts[scope].total).map(([scope,label]) => `${label}：${counts[scope].success} 个通过，${counts[scope].total - counts[scope].success} 个失败`).join('；');
      const unfinished = run.requestErrors.length ? `；${run.requestErrors.length} 个检测请求未完成：${run.requestErrors[0]}` : '';
      toast(`测速${unfinished ? '已处理' : '完成'}，${summary}${unfinished}${counts.node.total ? '。节点直连通过仅代表中转自身可用' : ''}。现有连接未受影响`, Boolean(unfinished));
    } catch (error) { if(ownsBatchCheck(run))toast(error.message, true); }
    finally { finishBatchCheck(run); }
  }

  function scanRelay(button) {
    if (state.settings.relayMode === 'direct') { location.hash='proxies'; return; }
    if (state.settings.relayMode !== 'auto') {
      const id = state.relay.currentBridgeId || state.settings.defaultBridgeId;
      return id ? checkBridges([id]) : toast('请先选择一个已启用的固定中转节点。',true);
    }
    return mutation(button,async () => {
      const result = await api('/admin/relay/scan',{method:'POST'});
      // The scan answers with the relay state and with the result of every
      // node, so the state is merged and the nodes are updated in place.
      state.relay = result.relay || state.relay;
      (result.items || []).forEach(item => {
        const bridge = state.bridges.find(b => b.id === item.id);
        applyBridgeHealth(bridge, item);
      });
      if (result.relay?.lastError === 'Import an enabled customer proxy before relay health checks') {
        toast('可以先使用节点行的“测速”检测基础链路；导入并启用原代理后，可进行完整链路自动优选。',true);
      } else if (result.relay?.lastError) toast(humanError(result.relay.lastError),true);
      else if (result.relay?.recoveryPending) toast('候选节点正在加速恢复，新连接仍会实际尝试候选；现有连接保持原节点',true);
      else if (result.relay?.chainError) toast('候选节点检测完成，节点可用；样本原代理链路未通过，请查看检测详情',true);
      else toast('候选节点检测完成，现有连接未受影响；原代理链路请在代理管理检测');
    });
  }

  function selectWorkspacePage(kind, checked) {
    const items = kind === 'server' ? filteredServerNodes() : kind === 'user' ? state.users : filteredProxies();
    const page = kind === 'server' ? state.serverPageIndex : kind === 'user' ? state.userPageIndex : state.pageIndex;
    const selection = kind === 'server' ? state.serverSelected : kind === 'user' ? state.userSelected : state.selected;
    items.slice((page-1)*pageSize,page*pageSize).filter(item => kind !== 'user' || item.id !== state.user.id).forEach(item => checked ? selection.add(item.id) : selection.delete(item.id));
    renderPage();
  }

  async function applyWorkspaceBatch(kind, ids, operation) {
    if (ids.length > 1000) throw new Error('每次最多操作 1,000 条记录，请分批选择。');
    const selection = kind === 'server' ? state.serverSelected : state.userSelected;
    const path = kind === 'server' ? '/admin/server-nodes/' : '/admin/users/';
    const actorId = state.user?.id;
    let completed = 0;
    for (const id of ids) {
      requireBatchAccount(actorId);
      if (kind === 'user' && id === actorId) continue;
      try {
        await api(`${path}${encodeURIComponent(id)}`,operation === 'delete' ? {method:'DELETE'} : {method:'PATCH',body:{enabled:operation === 'enable'}});
        requireBatchAccount(actorId);
        if (operation === 'delete') {
          selection.delete(id);
          const frozen = modalRoot.dataset.workspaceBatch && JSON.parse(modalRoot.dataset.workspaceBatch);
          if (frozen?.kind === kind && frozen.operation === operation) { frozen.ids=frozen.ids.filter(item=>item!==id); modalRoot.dataset.workspaceBatch=JSON.stringify(frozen); }
        }
        completed++;
      } catch(error) { throw new Error(`已处理 ${completed}/${ids.length} ${kind === 'server' ? '个节点' : '个账户'}；${error.message}`); }
    }
  }

  function confirmWorkspaceBatch(kind, operation) {
    const selection = kind === 'server' ? state.serverSelected : state.userSelected;
    const ids = [...selection].filter(id => kind !== 'user' || id !== state.user.id);
    if (!ids.length) return;
    if (ids.length > 1000) return toast('每次最多操作 1,000 条记录，请分批选择。',true);
    const label = operation === 'delete' ? '删除' : '停用';
    const unit = kind === 'server' ? '服务器节点' : '账户';
    const detail = kind === 'server' ? operation === 'delete' ? '接入地址、账密和订阅链接会失效。已建立的连接继续传输，此操作无法撤销。' : '不再接受新连接，已建立的连接继续传输。恢复后原地址、账密和订阅保持不变。' : operation === 'delete' ? '所选账户及其全部代理会被永久删除，此操作无法撤销。当前登录账户不参与操作。' : '所选账户将不能登录或接入代理；恢复后保留原映射。当前登录账户不参与操作。';
    confirmModal(`${label}所选 ${num(ids.length)} 个${unit}？`,detail,'confirm-workspace-batch',`${label}所选`,operation === 'delete');
    modalRoot.dataset.workspaceBatch = JSON.stringify({kind,ids,operation});
  }

  async function matchBridgeSubscription(query, version) {
    try {
      const result = await api('/admin/subscriptions/search', {method:'POST',body:{query}});
      if (version !== bridgeSearchVersion || state.page !== 'bridges' || !state.user) return;
      state.bridgeSearch = '';
      const matches = Array.isArray(result.items) ? result.items : [];
      state.bridgeMatchedSources = matches.map(s => s.id);
      state.bridgeSubscription = matches.length === 1 ? matches[0].id : 'matched';
      state.bridgePageIndex = 1;
      renderBridgePage();
      toast(matches.length ? `已按订阅地址匹配 ${matches.length} 个来源` : '未找到该订阅地址，请确认已经导入。', !matches.length);
    } catch (error) { if (version === bridgeSearchVersion) toast(error.message, true); }
  }

  const actions = {
    'auth-login': () => { state.authMode='login'; renderAuth(); },
    'auth-register': () => { state.authMode='register'; renderAuth(); },
    'toggle-password': () => { const input=document.querySelector('#auth-password'); input.type=input.type==='password' ? 'text' : 'password'; },
    'toggle-invitation': () => { const input=document.querySelector('#auth-invitation'); if(input) input.type=input.type==='password' ? 'text' : 'password'; },
    'account': () => { location.hash='account'; },
    'logout': async () => { stopBatchChecks(false); try { await api('/auth/logout',{method:'POST'}); resetWorkspaceSession(); modalBusy(false); closeModal(true); location.hash=''; renderAuth(); } catch(error) { toast(error.message,true); } },
    'menu': () => { document.querySelector('.shell').classList.toggle('menu-open'); },
    'close-menu': () => { document.querySelector('.shell').classList.remove('menu-open'); },
    'close-modal': closeModal,
    'refresh': () => loadPage(),
    'create-server-node': () => serverNodeModal(),
    'server-deployment-guide': serverDeploymentGuideModal,
    'edit-server-node': button => serverNodeModal(button.dataset.id),
    'detect-server-addresses': detectServerAddresses,
    'export-server-node': button => serverNodeExportModal(button.dataset.id),
    'copy-server-config': () => serverExportData && clipboard(serverExportData.text,'已复制当前节点配置'),
    'copy-server-password': () => serverExportData && clipboard(serverExportData.node.endpointPassword,'已复制节点接入密码'),
    'copy-server-subscription': () => serverExportData && clipboard(serverSubscriptionUrl(),'已复制 Clash 订阅地址'),
    'copy-server-network-guide': () => { const node = state.serverNodes.find(item => item.id === modalRoot.querySelector('.server-node-export')?.dataset.id); if (node) clipboard(serverNetworkGuideText(node),'已复制服务器放行说明'); },
    'copy-server-deployment-guide': () => clipboard(serverDeploymentGuideText(),'已复制新服务器部署说明'),
    'copy-server-all': copyServerAll,
    'reveal-server-password': () => { const field=modalRoot.querySelector('#server-export-password'); if(field)field.type=field.type==='password' ? 'text' : 'password'; },
    'reveal-server-subscription': () => { const field=modalRoot.querySelector('#server-export-subscription'); if(field)field.type=field.type==='password' ? 'text' : 'password'; },
    'clear-server-node-filter': () => { state.serverSearch=''; state.serverFilter='all'; state.serverPageIndex=1; renderPage(); },
    'select-server': button => { button.checked ? state.serverSelected.add(button.dataset.id) : state.serverSelected.delete(button.dataset.id); renderPage(); },
    'select-server-page': button => selectWorkspacePage('server',button.checked),
    'select-filtered-server': () => { filteredServerNodes().forEach(node => state.serverSelected.add(node.id)); renderPage(); },
    'clear-server-selection': () => { state.serverSelected.clear(); renderPage(); },
    'enable-selected-servers': button => { const ids=[...state.serverSelected]; return mutation(button,()=>applyWorkspaceBatch('server',ids,'enable'),'所选服务器节点已启用'); },
    'disable-selected-servers': () => confirmWorkspaceBatch('server','disable'),
    'delete-selected-servers': () => confirmWorkspaceBatch('server','delete'),
    'select-user': button => { if(button.dataset.id===state.user.id)return; button.checked ? state.userSelected.add(button.dataset.id) : state.userSelected.delete(button.dataset.id); renderPage(); },
    'select-user-page': button => selectWorkspacePage('user',button.checked),
    'select-filtered-user': () => { state.users.filter(u=>u.id!==state.user.id).forEach(u=>state.userSelected.add(u.id)); renderPage(); },
    'clear-user-selection': () => { state.userSelected.clear(); renderPage(); },
    'previous-user-page': () => { state.userPageIndex--; renderPage(); },
    'next-user-page': () => { state.userPageIndex++; renderPage(); },
    'enable-selected-users': button => { const ids=[...state.userSelected]; return mutation(button,()=>applyWorkspaceBatch('user',ids,'enable'),'所选账户已启用'); },
    'disable-selected-users': () => confirmWorkspaceBatch('user','disable'),
    'delete-selected-users': () => confirmWorkspaceBatch('user','delete'),
    'manage-invitations': invitationsModal,
    'create-invitation': () => invitationForm(),
    'copy-invitation': button => copyInvitation(button.dataset.id),
    'reveal-created-invitation': () => { const input=modalRoot.querySelector('#invitation-created-code'); if(input)input.classList.toggle('codes-masked'); },
    'copy-created-invitation': () => { const input=modalRoot.querySelector('#invitation-created-code'); if(input)clipboard(input.value,'全部激活码已复制'); },
    'toggle-invitation-record': button => { const item=state.invitations.find(entry=>entry.id===button.dataset.id); if(item) return invitationMutation(()=>api(`/admin/invitations/${encodeURIComponent(item.id)}`,{method:'PATCH',body:{enabled:!item.enabled}}),'激活码状态已更新'); },
    'delete-invitation': button => deleteInvitationModal(button.dataset.id),
    'previous-invitation-page': () => { state.invitationPageIndex--; return invitationsModal(false); },
    'next-invitation-page': () => { state.invitationPageIndex++; return invitationsModal(false); },
    'confirm-delete-invitation': () => invitationMutation(()=>api(`/admin/invitations/${encodeURIComponent(modalRoot.dataset.invitationId)}`,{method:'DELETE'}),'未使用激活码已删除'),
    'activate-account': () => activationModal(),
    'activate-user': button => activationModal(button.dataset.id),
    'toggle-activation-code': () => { const input=modalRoot.querySelector('#activation-code'); if(input)input.type=input.type==='password'?'text':'password'; },
    'delete-user': button => { const user=state.users.find(item=>item.id===button.dataset.id); if(!user)return; confirmModal('删除这个账户？',`“${esc(user.name)}”及其 ${num(user.proxyCount)} 条代理会被删除，操作无法撤销。邀请码与其他账户保留。`,'confirm-delete-user','删除账户',true); modalRoot.dataset.userId=user.id; },
    'confirm-delete-user': () => modalMutation(async () => { await api(`/admin/users/${encodeURIComponent(modalRoot.dataset.userId)}`,{method:'DELETE'}); state.userSelected.delete(modalRoot.dataset.userId); },'账户已删除'),
    'confirm-workspace-batch': () => {
      const batch = JSON.parse(modalRoot.dataset.workspaceBatch);
      return modalMutation(()=>applyWorkspaceBatch(batch.kind,batch.ids,batch.operation),batch.kind === 'server' ? '服务器节点批量操作完成，现有连接继续传输' : '账户接入状态已更新');
    },
    'previous-server-page': () => { state.serverPageIndex--; renderPage(); },
    'next-server-page': () => { state.serverPageIndex++; renderPage(); },
    'toggle-server-node': button => {
      const node=state.serverNodes.find(item=>item.id===button.dataset.id); if(!node)return;
      if (!node.enabled) return mutation(button,()=>api(`/admin/server-nodes/${encodeURIComponent(node.id)}`,{method:'PATCH',body:{enabled:true}}),'服务器节点已启用');
      confirmModal('停用服务器节点？',`“${esc(node.name)}”将停止接收新连接，已建立的连接继续传输。地址、账密和订阅链接保留，启用后可继续使用。`,'confirm-disable-server-node','停用节点');
      modalRoot.dataset.serverNodeId=node.id;
    },
    'confirm-disable-server-node': () => modalMutation(()=>api(`/admin/server-nodes/${encodeURIComponent(modalRoot.dataset.serverNodeId)}`,{method:'PATCH',body:{enabled:false}}),'服务器节点已停用，现有连接继续传输'),
    'delete-server-node': button => {
      const node=state.serverNodes.find(item=>item.id===button.dataset.id); if(!node)return;
      confirmModal('删除服务器节点？',`“${esc(node.name)}”的接入地址、账密和 Clash 订阅链接将失效。已建立的连接继续传输，不再接收新连接。此操作无法撤销。`,'confirm-delete-server-node','删除节点',true);
      modalRoot.dataset.serverNodeId=node.id;
    },
    'confirm-delete-server-node': () => modalMutation(()=>api(`/admin/server-nodes/${encodeURIComponent(modalRoot.dataset.serverNodeId)}`,{method:'DELETE'}),'服务器节点已删除'),
    'import-proxies': () => importModal(),
    'import-bridges': () => importModal(true),
    'manage-subscriptions': subscriptionsModal,
    'filter-subscription': button => { state.bridgeSearch=''; state.bridgeSubscription=button.dataset.id; state.bridgeFilter='all'; state.bridgePageIndex=1; closeModal(); renderBridgePage(); },
    'rename-subscription': button => renameSubscriptionModal(button.dataset.id),
    'delete-subscription': button => deleteSubscriptionModal(button.dataset.id),
    'confirm-delete-subscription': async () => {
      await modalMutation(async () => { const result = await api(`/admin/subscriptions/${encodeURIComponent(modalRoot.dataset.subscriptionId)}`,{method:'DELETE'}); toast(`已删除 ${num(result.deletedNodeIds?.length || 0)} 个所属节点${result.retainedNodeIds?.length ? `，保留 ${num(result.retainedNodeIds.length)} 个其他订阅共用节点` : ''}`); });
    },
    'bridge-more': button => bridgeMoreModal(button.dataset.id),
    'select-bridge': button => { button.checked ? state.bridgeSelected.add(button.dataset.id) : state.bridgeSelected.delete(button.dataset.id); renderBridgePage(); },
    'select-bridge-page': button => { bridgePageItems().forEach(b => button.checked ? state.bridgeSelected.add(b.id) : state.bridgeSelected.delete(b.id)); renderBridgePage(); },
    'select-filtered-bridges': () => { filteredBridges().forEach(b => state.bridgeSelected.add(b.id)); renderBridgePage(); },
    'clear-bridge-selection': () => { state.bridgeSelected.clear(); renderBridgePage(); },
    'clear-bridge-filter': () => { bridgeSearchVersion++; state.bridgeSearch=''; state.bridgeSubscription='all'; state.bridgeFilter='all'; state.bridgePageIndex=1; renderBridgePage(); },
    'previous-bridge-page': () => { state.bridgePageIndex--; renderBridgePage(); },
    'next-bridge-page': () => { state.bridgePageIndex++; renderBridgePage(); },
    'check-bridge': button => checkBridges([button.dataset.id]),
    'check-selected-bridges': () => checkBridges([...state.bridgeSelected]),
    'cancel-batch-check': () => { stopBatchChecks(); toast('已停止检测'); },
    'add-selected-candidates': button => selectedCandidates(button,true),
    'remove-selected-candidates': button => selectedCandidates(button,false),
    'delete-selected-bridges': () => {
      const ids = [...state.bridgeSelected];
      if (!ids.length) return;
      if (ids.length > 1000) return toast('每次最多删除 1,000 个节点，请分批选择。',true);
      const current = state.relay.currentBridgeId || state.settings.defaultBridgeId;
      confirmModal(`删除所选 ${num(ids.length)} 个节点？`,`所选节点会从全部订阅来源和优选候选中移除。${ids.includes(current) ? '包含当前中转，删除后请确认新的中转已配置。' : ''}<br><br>它们不再承接新连接，已建立的连接继续传输。此操作无法撤销。`,'confirm-delete-selected-bridges','删除所选',true);
      modalRoot.dataset.bridgeIds = JSON.stringify(ids);
    },
    'confirm-delete-selected-bridges': () => modalMutation(async () => {
      const result = await api('/admin/bridges/delete',{method:'POST',body:{ids:JSON.parse(modalRoot.dataset.bridgeIds)}});
      (result.deletedIds || []).forEach(id => state.bridgeSelected.delete(id));
      toast(`已删除 ${num(result.count || result.deletedIds?.length)} 个节点，现有连接未受影响`);
    }),
    'add-bridge': addBridgeModal,
    'export-proxies': exportModal,
    'clear-selection': () => { state.selected.clear(); renderPage(); },
    'clear-proxy-selection': () => { state.selected.clear(); renderPage(); },
    'select-proxy-page': button => selectWorkspacePage('proxy',button.checked),
    'select-filtered-proxy': () => { state.selected = new Set(filteredProxies().map(p => p.id)); renderPage(); },
    'clear-filter': () => { state.search=''; state.filter='all'; state.pageIndex=1; renderPage(); },
    'previous-page': () => { state.pageIndex--; renderPage(); },
    'next-page': () => { state.pageIndex++; renderPage(); },
    'scope-own': () => changeScope('own'),
    'scope-all': () => changeScope('all'),
    'select-proxy': (button) => { button.checked ? state.selected.add(button.dataset.id) : state.selected.delete(button.dataset.id); renderPage(); },
    'select-page': (button) => { const items=filteredProxies().slice((state.pageIndex-1)*pageSize,state.pageIndex*pageSize); items.forEach(p=>button.checked ? state.selected.add(p.id) : state.selected.delete(p.id)); renderPage(); },
    'check-proxy': (button) => mutation(button,()=>api(`/proxies/${encodeURIComponent(button.dataset.id)}/check`,{method:'POST'}),'链路检测完成，请查看状态'),
    'copy-proxy': button => copyProxy(button),
    'copy-individual': button => copyProxy(button,'individual'),
    'proxy-more': button => proxyMoreModal(button.dataset.id),
    'proxy-port': button => proxyPortModal(button.dataset.id),
    'acquire-proxy-port': button => portMutation(button.dataset.id,'allocate',{fixed:modalRoot.querySelector('#port-acquire-pinned')?.checked || false}),
    'pin-proxy-port': button => portMutation(button.dataset.id,'pin',{fixed:true}),
    'unpin-proxy-port': button => portMutation(button.dataset.id,'renew',{fixed:false}),
    'release-proxy-port': button => { const p=state.proxies.find(p=>p.id===button.dataset.id); if(!p)return; confirmModal('释放独立端口？',`“${esc(p.name)}”的独立端口会停止监听，旧独立入口将不能继续使用。共享入口与接入账密保持不变；再次申请后请重新导出独立入口。有活跃连接时不会释放。`,'confirm-release-proxy-port','释放端口',true); modalRoot.dataset.recordId=p.id; },
    'confirm-release-proxy-port': () => portMutation(modalRoot.dataset.recordId,'release'),
    'edit-proxy': button => editRecordModal(button.dataset.id),
    'toggle-proxy': button => { const p=state.proxies.find(p=>p.id===button.dataset.id); if(p) { closeModal(); mutation(button,()=>api(`/proxies/${encodeURIComponent(p.id)}`,{method:'PATCH',body:{enabled:!p.enabled}}),p.enabled ? '代理已停用，原映射已保留' : '代理已启用'); } },
    'delete-proxy': button => { const p=state.proxies.find(p=>p.id===button.dataset.id); if(!p)return; confirmModal('删除这条代理？',`“${esc(p.name)}”及其转发入口会被移除。需要临时停止时，也可以选择停用。`,'confirm-delete-proxy','删除代理',true); modalRoot.dataset.recordId=p.id; },
    'confirm-delete-proxy': () => modalMutation(()=>api(`/proxies/${encodeURIComponent(modalRoot.dataset.recordId)}`,{method:'DELETE'}),'代理已删除'),
    'rotate-proxy': button => { const p=state.proxies.find(p=>p.id===button.dataset.id); if(!p)return; confirmModal('更新接入凭据？',`“${esc(p.name)}”的原凭据会立即失效。更新后请重新复制入口，并替换其他软件中的配置。`,'confirm-rotate-proxy','更新凭据'); modalRoot.dataset.recordId=p.id; },
    'confirm-rotate-proxy': () => modalMutation(()=>api(`/proxies/${encodeURIComponent(modalRoot.dataset.recordId)}/credentials`,{method:'POST'}),'接入凭据已更新，请重新复制入口'),
    'check-selected': button => checkSelected(button),
    'enable-selected': button => bulkUpdate(button,true),
    'disable-selected': button => bulkUpdate(button,false),
    'delete-selected': () => { const ids=[...state.selected]; if(!ids.length)return; if(ids.length>10000)return toast('每次最多删除 10,000 条代理，请分批选择。',true); confirmModal('删除选中的代理？',`将一次删除 ${num(ids.length)} 条已选代理及其转发入口。此操作无法撤销。`,'confirm-delete-selected','删除所选',true); modalRoot.dataset.proxyIds=JSON.stringify(ids); },
    'confirm-delete-selected': () => modalMutation(async()=>{ const ids=JSON.parse(modalRoot.dataset.proxyIds); const actorId=state.user?.id; requireBatchAccount(actorId); const result=await api('/proxies/delete',{method:'POST',body:{ids}}); requireBatchAccount(actorId); ids.forEach(id=>state.selected.delete(id)); modalRoot.dataset.proxyIds='[]'; return result; },result=>result?.syncWarning ? '代理已删除，但转发配置同步失败，请刷新检查。' : '所选代理已删除'),
    'copy-export': () => clipboard(modalRoot.querySelector('#export-output').value),
    'download-export': () => { const text=modalRoot.querySelector('#export-output').value; const url=URL.createObjectURL(new Blob([text],{type:'text/plain;charset=utf-8'})); const a=document.createElement('a'); a.href=url; a.download=`unicorn-proxies-${new Date().toISOString().slice(0,10)}.txt`; a.click(); setTimeout(()=>URL.revokeObjectURL(url),1000); toast('导出文件已生成'); },
    'edit-user': button => editUserModal(button.dataset.id),
    'edit-bridge': button => editRecordModal(button.dataset.id,true),
    'scan-relay': scanRelay,
    'candidate-bridge': async button => {
      const previous = (state.settings.relayCandidateIds || []).includes(button.dataset.id);
      const ids = new Set(state.settings.relayCandidateIds || []);
      button.checked ? ids.add(button.dataset.id) : ids.delete(button.dataset.id);
      const saved = await updateRelayCandidates(button, [...ids]);
      if (!saved && button.isConnected) button.checked = previous;
    },
    'select-hk-candidates': async button => { const ids = hongKongCandidates(); if (!ids.length) return toast('没有找到已启用且名称标注香港的节点，请手动勾选。', true); await updateRelayCandidates(button, ids); },
    'settings-select-hk': () => {
      const ids = new Set(hongKongCandidates());
      if (!ids.size) return toast('没有找到已启用且名称标注香港的节点，请手动勾选。', true);
      document.querySelectorAll('#settings-form input[name="relayCandidateIds"]').forEach(input => { input.checked = ids.has(input.value); });
      toast(`已选择 ${ids.size} 个香港候选，保存后生效`);
    },
    'toggle-bridge': button => { const b=state.bridges.find(b=>b.id===button.dataset.id); if(b) { closeModal(); return mutation(button,()=>api(`/admin/bridges/${encodeURIComponent(b.id)}`,{method:'PATCH',body:{enabled:!b.enabled}}),b.enabled ? '中转节点已停用' : '中转节点已启用'); } },
    'default-bridge': button => { closeModal(); return mutation(button,()=>api('/admin/settings',{method:'PATCH',body:{defaultBridgeId:button.dataset.id,relayMode:'manual'}}),'已改为固定节点，现有连接保持原节点'); },
    'delete-bridge': button => { const b=state.bridges.find(b=>b.id===button.dataset.id); if(!b)return; confirmModal('删除中转节点？',`“${esc(b.name)}”会从所有订阅来源中移除，不再承接新连接；已建立的连接继续传输。${b.id===(state.relay.currentBridgeId || state.settings.defaultBridgeId) ? '<br><br>这是当前使用的中转，删除后请确认新的中转已配置。' : ''}`,'confirm-delete-bridge','删除节点',true); modalRoot.dataset.recordId=b.id; },
    'confirm-delete-bridge': () => modalMutation(()=>api(`/admin/bridges/${encodeURIComponent(modalRoot.dataset.recordId)}`,{method:'DELETE'}),'中转节点已删除'),
    'start-core': button => mutation(button,()=>api('/admin/core/start',{method:'POST'}),'共享转发核心已恢复共享端口监听'),
    'stop-core': () => confirmModal('停止共享转发核心？','停止后关闭共享代理入口的监听，不再接受新连接；已经建立的连接保持不变。有活跃连接时不会停止，请待现有连接结束后操作。自建 HTTP / SOCKS5 中转不受影响。','confirm-stop-core','停止核心',true),
    'confirm-stop-core': () => modalMutation(()=>api('/admin/core/stop',{method:'POST'}),'共享转发核心已停止，已有连接保持'),
  };
  function changeScope(scope) { state.scope=scope; state.selected.clear(); state.pageIndex=1; loadPage(); }
  function bulkUpdate(button,enabled) { const ids=[...state.selected]; const actorId=state.user?.id; if(!ids.length)return; if(ids.length>1000)return toast('每次最多操作 1,000 条代理，请分批选择。',true); return mutation(button,async()=>{ for(const id of ids) { requireBatchAccount(actorId); await api(`/proxies/${encodeURIComponent(id)}`,{method:'PATCH',body:{enabled}}); } },enabled ? '所选代理已启用' : '所选代理已停用'); }
  async function checkSelected() {
    if (state.busy) return;
    const ids = [...state.selected];
    if (!ids.length) return;
    if (ids.length > 1000) return toast('每次最多检测 1,000 条代理，请分批选择。',true);
    const run = startBatchCheck('proxies', ids);
    try {
      await checkPool(run, 16, (id, signal) => api('/proxies/check', {method: 'POST', body: {ids: [id]}, signal, timeoutMs: 20000}), (id, result) => {
        const proxy = state.proxies.find(item => item.id === id);
        if (proxy) { Object.assign(proxy, result); delete proxy.checkRequestError; }
      });
      if (!ownsBatchCheck(run)) return;
      if (run.cancelled) toast(`检测已停止，已处理 ${run.done}/${run.total} 条代理`, true);
      else if (run.requestErrors.length) toast(`已完成 ${run.done - run.requestErrors.length}/${run.total} 条代理的链路检测；${run.requestErrors.length} 个检测请求未完成：${run.requestErrors[0]}`, true);
      else toast(`已完成 ${run.done} 条代理的链路检测`);
    } catch (error) { if(ownsBatchCheck(run))toast(error.message, true); }
    finally { finishBatchCheck(run); }
  }

  document.addEventListener('click', async event => {
    if(event.target.classList.contains('modal-backdrop')) { closeModal(); return; }
    const button=event.target.closest('[data-action]');
    if(!button || button.disabled)return;
    if(state.busy && /^(select-|clear-.*selection|scope-)/.test(button.dataset.action)) { event.preventDefault(); return; }
    const action=actions[button.dataset.action];
    if(action) { if(button.type!=='checkbox')event.preventDefault(); try { await action(button); } catch(error) { toast(error.message,true); } }
  });
  document.addEventListener('keydown',event=>{
    if(!modalRoot.firstElementChild)return;
    if(event.key==='Escape'){ event.preventDefault(); closeModal(); }
    if(event.key==='Tab'){
      const elements=[...modalRoot.querySelectorAll('button:not(:disabled),input:not(:disabled):not([type="file"]),textarea:not(:disabled),select:not(:disabled),a[href]')];
      const first=elements[0],last=elements.at(-1);
      if(event.shiftKey && document.activeElement===first){ event.preventDefault(); last?.focus(); }
      else if(!event.shiftKey && document.activeElement===last){ event.preventDefault(); first?.focus(); }
    }
  });
  document.addEventListener('input',event=>{
    if(event.target.id==='server-node-search') {
      clearTimeout(serverSearchTimer); const value=event.target.value; const position=event.target.selectionStart;
      serverSearchTimer=setTimeout(()=>{ if(state.page!=='servers')return; state.serverSearch=value; state.serverPageIndex=1; renderPage(); const field=document.querySelector('#server-node-search'); field?.focus(); try { field?.setSelectionRange(position,position); } catch{} },180);
    }
    if(event.target.id==='proxy-search'){
      clearTimeout(searchTimer); const value=event.target.value; const position=event.target.selectionStart;
      searchTimer=setTimeout(()=>{ state.search=value; state.pageIndex=1; renderPage(); const field=document.querySelector('#proxy-search'); field?.focus(); try { field?.setSelectionRange(position,position); } catch {} },180);
    }
    if(event.target.id==='bridge-search') {
      clearTimeout(bridgeSearchTimer);
      const value = event.target.value.trim();
      const version = ++bridgeSearchVersion;
      bridgeSearchTimer=setTimeout(() => {
        if (/^https?:\/\//i.test(value)) return matchBridgeSubscription(value, version);
        state.bridgeSearch=value; state.bridgePageIndex=1; renderBridgePage();
      },220);
    }
    if(event.target.id==='subscription-search') {
      clearTimeout(sourceSearchTimer);
      const value = event.target.value.trim();
      const version = ++sourceSearchVersion;
      sourceSearchTimer=setTimeout(async () => {
        if (!/^https?:\/\//i.test(value)) {
          state.subscriptionSearch=value; state.subscriptionMatches=null; renderSubscriptionList(); return;
        }
        try {
          const result = await api('/admin/subscriptions/search',{method:'POST',body:{query:value}});
          if (version !== sourceSearchVersion || !modalRoot.querySelector('#subscription-list')) return;
          state.subscriptionSearch='';
          state.subscriptionMatches = (Array.isArray(result.items) ? result.items : []).map(s => s.id);
          const field = modalRoot.querySelector('#subscription-search');
          if (field) { field.value=''; field.placeholder='已按订阅地址匹配，可输入名称重新搜索'; }
          renderSubscriptionList();
        } catch(error) { if (version === sourceSearchVersion) toast(error.message,true); }
      },220);
    }
    if(event.target.id==='import-text')updateLineCount();
  });
  document.addEventListener('change',async event=>{
    if(event.target.id==='invitation-duration') {
      const custom = event.target.value === 'custom';
      const fields = modalRoot.querySelector('#invitation-custom-duration');
      if(fields) { fields.hidden = !custom; fields.querySelectorAll('input,select').forEach(field => { field.disabled = !custom; }); }
    }
    if(event.target.id==='invitation-duration-unit') {
      const input = modalRoot.querySelector('#invitation-duration-value');
      if(input)input.max = String(Math.floor(315360000 / Number(event.target.value)));
    }
    if(event.target.id==='server-node-filter'){ state.serverFilter=event.target.value; state.serverPageIndex=1; renderPage(); }
    if(['server-export-family','server-export-format'].includes(event.target.id))await updateServerExport();
    if(event.target.id==='server-export-reveal')renderServerExportSecret();
    if(event.target.id==='proxy-filter'){ state.filter=event.target.value; state.pageIndex=1; renderPage(); }
    if(event.target.id==='bridge-subscription-filter'){ bridgeSearchVersion++; state.bridgeSubscription=event.target.value; state.bridgePageIndex=1; renderBridgePage(); }
    if(event.target.id==='bridge-status-filter'){ state.bridgeFilter=event.target.value; state.bridgePageIndex=1; renderBridgePage(); }
    if(event.target.id==='bridge-check-scope'){ state.bridgeCheckScope=event.target.value==='chain'?'chain':'node'; renderBridgePage(); }
    if(event.target.id==='import-file' && event.target.files[0])readImportFile(event.target.files[0]);
    if(['export-format','export-mode','export-protocol'].includes(event.target.id))updateExport();
    if(event.target.id === 'relay-mode') {
      document.querySelector('#relay-auto-fields').hidden = event.target.value !== 'auto';
      document.querySelector('#relay-manual-fields').hidden = event.target.value !== 'manual';
    }
    if(event.target.id === 'relay-mode-quick') {
      const field = event.target;
      const previous = state.settings.relayMode || 'manual';
      if (field.value === 'auto' && !(state.settings.relayCandidateIds || []).length) {
        field.value = previous;
        toast('请先勾选候选节点，或者点击“选择香港候选”。', true);
        return;
      }
      const saved = await mutation(field, () => api('/admin/settings', {method: 'PATCH', body: {relayMode: field.value}}), '中转方式已更新，现有连接保持原节点');
      if (!saved && field.isConnected) field.value = previous;
    }
  });

  document.addEventListener('submit',async event=>{
    const form=event.target;
    if(!form.id)return;
    event.preventDefault();
    const data=Object.fromEntries(new FormData(form));
    if(form.id==='auth-form'){
      const button=form.querySelector('[type="submit"]'); button.disabled=true; button.textContent='正在进入…';
      document.querySelector('#auth-error').innerHTML='';
      try {
        const path=state.setupRequired ? '/setup' : state.authMode==='register' ? '/auth/register' : '/auth/login';
        const result=await api(path,{method:'POST',body:data}); state.user=result.user; state.setupRequired=false; state.authMode='login'; state.page='overview'; history.replaceState(null,'','#overview'); renderShell(); await loadPage(); if(result.runtimeWarning)toast(humanError(result.runtimeWarning),true);
      } catch(error){ const target=document.querySelector('#auth-error'); if(target)target.innerHTML=`<div class="auth-error" role="alert">${esc(error.message)}</div>`; if(error.activationApplied){ const field=document.querySelector('#auth-invitation'); if(field)field.value=''; } }
      finally { if(button.isConnected){ button.disabled=false; button.innerHTML=state.setupRequired ? '创建管理员并进入' : state.authMode==='register' ? '创建账户' : '登录工作台'; } }
    } else if(form.id==='proxy-import-form' || form.id==='bridge-import-form'){
      const bridge=form.id==='bridge-import-form';
      if(bridge && !data.url?.trim() && !data.text?.trim())return formError(new Error('请填写订阅地址或粘贴节点配置。'));
      modalBusy(true);
      try {
        const result=await api(bridge ? '/admin/bridges/import' : '/proxies/import',{method:'POST',body:data});
        modalBusy(false);
        const importedItems = Array.isArray(result.items) ? result.items : [];
        const imported=bridge ? result.linkedCount ?? importedItems.length : importedItems.length; const errors=result.errors || [];
        const details=errors.map(item=>typeof item==='string' ? humanError(item) : `${item.line ? `第 ${item.line} 行：` : ''}${humanError(item.error || item.message || '导入失败')}`).join('\n');
        showModal(imported ? '导入完成' : '导入未完成',bridge ? '节点已保存在你的工作台。' : '代理记录与独立接入凭据已保存在你的账户。',`<div class="import-result">${icon(imported ? 'check' : 'info')} 成功导入 <strong>${imported}</strong> ${bridge ? '个节点' : '条代理'}${errors.length ? `，${errors.length} 条未导入` : ''}。</div>${errors.length ? `<div class="import-errors">${esc(details)}</div>` : ''}<p class="caption" style="margin-top:17px">${bridge ? '请选择一个默认中转。停止共享核心后中转节点不可用。' : '默认使用共享入口，新增代理不占独立端口。到列表检测完整链路后即可复制使用；需要独立端口时再申请。'}</p>`,btn('继续导入',bridge ? 'import-bridges' : 'import-proxies')+btn('完成','close-modal','primary'));
        await loadPage(true);
      } catch(error){ modalBusy(false); formError(error); }
    } else if(form.id==='server-node-form'){
      const body={name:data.name,ipv4:data.ipv4.trim(),ipv6:data.ipv6.trim(),hostname:data.hostname.trim()};
      body.ssEnabled = form.elements.ssEnabled.checked;
      body.ssPort = Number(data.ssPort || 0);
      body.ssMethod = data.ssMethod || 'aes-256-gcm';
      body.ssUdp = form.elements.ssUdp.checked;
      if (data.ssPassword) body.ssPassword = data.ssPassword;
      if(!form.dataset.id) {
        body.port=Number(data.port); body.listenHost=data.listenHost.trim() || '::';
        if(data.endpointUsername.trim())body.endpointUsername=data.endpointUsername.trim();
        if(data.endpointPassword)body.endpointPassword=data.endpointPassword;
      }
      modalBusy(true);
      try {
        const result=await api(`/admin/server-nodes${form.dataset.id ? `/${encodeURIComponent(form.dataset.id)}` : ''}`,{method:form.dataset.id ? 'PATCH' : 'POST',body});
        const edit=Boolean(form.dataset.id);
        modalBusy(false); closeModal(); toast(edit ? '服务器节点已更新' : '服务器节点已创建，入口长期有效');
        await loadPage(true);
        if(!edit && result.id)await serverNodeExportModal(result.id);
      } catch(error) { modalBusy(false); formError(error); }
    } else if(form.id==='bridge-form'){
      data.port=Number(data.port);
      await modalMutation(()=>api('/admin/bridges',{method:'POST',body:data}),'中转节点已添加');
    } else if(form.id==='rename-subscription-form'){
      await modalMutation(()=>api(`/admin/subscriptions/${encodeURIComponent(form.dataset.id)}`,{method:'PATCH',body:{name:data.name}}),'订阅名称已更新');
    } else if(form.id==='edit-record-form'){
      const base=form.dataset.kind==='bridge' ? '/admin/bridges' : '/proxies';
      await modalMutation(()=>api(`${base}/${encodeURIComponent(form.dataset.id)}`,{method:'PATCH',body:{name:data.name}}),'名称已更新');
    } else if(form.id==='edit-user-form'){
      const body={role:data.role,enabled:form.elements.enabled.checked};
      await modalMutation(()=>api(`/admin/users/${encodeURIComponent(form.dataset.id)}`,{method:'PATCH',body}),'账户权限已更新');
    } else if(form.id==='activation-form'){
      const actorId = state.user?.id;
      const id = form.dataset.userId;
      await modalMutation(async()=>{
        const result = await api(id ? `/admin/users/${encodeURIComponent(id)}/activate` : '/auth/activate',{method:'POST',body:{invitationCode:data.invitationCode.trim()}});
        if(state.user?.id===actorId && !id)state.user=result.user;
        if(state.user?.id===actorId && result.runtimeWarning)toast(humanError(result.runtimeWarning),true);
      },'使用时长已补充，账户数据保持不变');
    } else if(form.id==='invitation-form'){
      const durationSeconds=data.duration==='permanent' ? null : data.duration==='custom' ? Number(data.durationValue)*Number(data.durationUnit) : Number(data.duration);
      const body={quantity:Number(data.quantity),durationSeconds};
      if(!Number.isInteger(body.quantity) || body.quantity<1 || body.quantity>1000)return formError(new Error('生成数量需要填写 1–1,000 的整数。'));
      if(durationSeconds!==null && (!Number.isSafeInteger(durationSeconds) || durationSeconds<1 || durationSeconds>315360000))return formError(new Error('请选择永久，或填写不超过 3,650 天的使用时长。'));
      const actorId=state.user?.id;
      modalBusy(true);
      try {
        const result=await api('/admin/invitations',{method:'POST',body});
        // The busy mark is released before the account is compared, so that a
        // modal can never stay locked.
        modalBusy(false);
        if(state.user?.id!==actorId)return;
        closeModal();
        const created = Array.isArray(result.items) ? result.items : [];
        showModal('激活码已创建',`${num(result.count || created.length)} 个激活码 · ${esc(durationLabel(durationSeconds))}使用时长`,`<div class="form-field"><div class="activation-code-heading"><label for="invitation-created-code">生成的激活码</label>${btn('显示 / 隐藏','reveal-created-invitation','sm','eye')}</div><textarea id="invitation-created-code" class="code-block codes-masked" rows="${Math.min(Math.max(created.length,3),8)}" readonly spellcheck="false" autocomplete="off">${esc(created.map(item=>item.code).join('\n'))}</textarea><span class="help">每行一个激活码，使用一次后从管理列表移除。关闭后，未使用的码仍可在管理列表中复制。</span></div>`,btn('返回管理','manage-invitations')+btn('复制全部','copy-created-invitation','primary','copy'));
        await loadPage(true);
      } catch(error) { modalBusy(false); if(state.user?.id===actorId){ formError(error); const custom=modalRoot.querySelector('#invitation-custom-duration'); if(custom?.hidden)custom.querySelectorAll('input,select').forEach(field=>{field.disabled=true;});} }
    } else if(form.id==='settings-form'){
      const button=form.querySelector('[type="submit"]'); button.disabled=true;
      document.querySelector('#settings-error').innerHTML='';
      try {
        const relayCandidateIds = new FormData(form).getAll('relayCandidateIds');
        if (relayCandidateIds.length > 50) throw new Error('最多选择 50 个候选节点，请取消部分选择。');
        if (data.relayMode === 'auto' && !relayCandidateIds.length) throw new Error('请先选择至少一个已启用的中转候选节点。');
        const numericSettings = {};
        for (const key of ['proxySharedPort','relayCheckIntervalSec','relaySwitchThresholdPercent','relayFailureThreshold','relayMinHoldSec','individualPortIdleMinutes','individualPortLimitPerUser','individualPortTotalLimit']) numericSettings[key] = Number(data[key]);
        const result=await api('/admin/settings',{method:'PATCH',body:{...data,...numericSettings,relayCandidateIds,registrationEnabled:form.elements.registrationEnabled.checked,defaultBridgeId:data.defaultBridgeId || null}});
        state.settings=result.settings; state.registrationEnabled=result.settings.registrationEnabled; toast('设置已保存'); await loadPage(true);
      } catch(error){ const target=document.querySelector('#settings-error'); const detail = error.status === 409 ? `${error.message} 当前设置未保存，正在使用的连接未被中断。` : error.message; if(target)target.innerHTML=`<div class="form-error" role="alert">${esc(detail)}</div>`; target?.scrollIntoView({block:'nearest',behavior:'smooth'}); }
      finally { if(button.isConnected)button.disabled=false; }
    } else if(form.id==='password-form'){
      const target=document.querySelector('#password-error'); target.innerHTML='';
      if(data.password !== data.confirmPassword) { target.innerHTML='<div class="form-error" role="alert">两次输入的新密码不一致。</div>'; return; }
      const button=form.querySelector('[type="submit"]'); button.disabled=true;
      try {
        const result=await api('/auth/password',{method:'POST',body:{currentPassword:data.currentPassword,password:data.password}});
        state.user=result.user; form.reset(); toast('登录密码已更新，其他设备需要重新登录');
      } catch(error) { if(target.isConnected)target.innerHTML=`<div class="form-error" role="alert">${esc(error.message)}</div>`; }
      finally { if(button.isConnected)button.disabled=false; }
    }
  });

  function route() {
    if(!state.user)return;
    let page=location.hash.slice(1) || 'overview';
    if(!Object.hasOwn(pageLabels,page) || !admin() && ['users','bridges','settings','servers'].includes(page))page='overview';
    state.page=page; state.pageIndex=1; renderShell(); loadPage();
  }
  window.addEventListener('hashchange',route);
  window.addEventListener('pagehide', () => stopBatchChecks(false));
  setInterval(async () => {
    if (!admin() || !['overview','bridges'].includes(state.page) || state.busy || document.hidden || modalRoot.firstElementChild || document.activeElement?.closest('.bridge-list,.relay-toolbar')) return;
    const loadId = state.loadId;
    const userId = state.user.id;
    try {
      const result = await api('/admin/relay');
      if (loadId !== state.loadId || state.user?.id !== userId || state.busy || modalRoot.firstElementChild) return;
      state.relay = result.relay;
      if (state.page === 'bridges') renderPage();
      else { const summary = document.querySelector('.relay-overview'); if (summary) summary.outerHTML = relayOverview(); }
    } catch { /* Leave the last visible status intact; explicit refresh reports failures. */ }
  }, 10000);
  async function boot() {
    try {
      const setup=await api('/setup'); state.setupRequired=setup.setupRequired; state.registrationEnabled=setup.registrationEnabled;
      if(!state.setupRequired){
        try { const me=await api('/me'); state.user=me.user; state.registrationEnabled=me.registrationEnabled; } catch(error){ if(error.status !== 401)throw error; }
      }
      if(state.user)route(); else renderAuth();
    } catch(error){ app.innerHTML=`<div class="boot-screen"><img src="/brand.svg" alt="" width="52" height="52"><span>工作台暂时无法连接</span><p>${esc(error.message)}</p>${btn('重新连接','retry-boot','primary','refresh')}</div>`; actions['retry-boot']=boot; }
  }
  boot();
})();
