// 会话数据卷: key 列表 / 标签页 / 连接树 的生命周期跨组件, 统一由 MainPage 持有,
// 这里只放读写这些数据的逻辑, 不掺 UI
import Api from '../../api'
import { broomSvg } from '../utils/icons'

// 连接表单的初始值。mode/masterName/sentinels 是哨兵模式加的字段,
// 单机模式下隐藏但保留, 切回来时填过的内容不会丢。
export function defaultConnectionForm() {
    return {
        title: '',
        mode: 'standalone',
        ip: '',
        port: '6379',
        masterName: '',
        sentinels: '',
        auth: '',
        readonly: false,
        username: ''
    }
}

export default {
    methods: {
    // ---- 连接与 DB 树 ----
    getConnectionList() {
        this.connectionTreeList = []
        this.connectionListData = []
        Api.connectionList((res) => {
            this.modal_loading = false
            if (res.status !== 200) return
            this.connectionListData = res.data
            this.connectionTreeList = res.data.map((item) => ({
                title: item.title,
                expand: false,
                loading: false,
                state: 'idle', // idle / connecting / online / error
                action: 'dblist',
                data: item,
                render: this.connectionRenderFunc,
                children: []
            }))
        })
    },
    connectionRenderFunc(h, { root, node, data }) {
        return h('span', { class: 'node-row' }, [
            h('span', {
                class: 'node-label',
                on: {
                    click: (event) => {
                        // 点连接名和点箭头等价: 收起展开、首次点击即发起连接
                        if (data.state === 'connecting') return
                        const row = event.currentTarget.closest('li')
                        const arrow = row && row.querySelector('.ivu-tree-arrow')
                        if (arrow) arrow.click()
                    }
                }
            }, [
                h('span', {
                    class: ['node-status', 'is-' + (data.state || 'idle')],
                    attrs: { title: this.connectionStateText(data.state) }
                }),
                h('Icon', { props: { type: 'md-server' } }),
                h('span', { attrs: { title: data.title } }, data.title)
            ]),
            h('span', { class: 'node-actions' }, [
                h('Button', {
                    attrs: { title: '断开连接' },
                    props: Object.assign({}, this.buttonProps, { icon: 'md-power' }),
                    on: { click: () => this.disconnectConnection(data) }
                }),
                h('Button', {
                    attrs: { title: '删除连接' },
                    class: 'danger',
                    props: Object.assign({}, this.buttonProps, { icon: 'md-trash' }),
                    on: { click: () => this.removeConnection(data, node) }
                })
            ])
        ])
    },
    connectionStateText(state) {
        const text = { connecting: '连接中', online: '已连接', error: '连接失败' }
        return text[state] || '未连接'
    },
    disconnectConnection(data) {
        if (data.children.length === 0) {
            this.$Message.error('连接未开启或已关闭')
            return
        }
        this.$confirm('是否要断开数据库连接?', () => {
            data.expand = false
            this.$set(data, 'state', 'idle')
            this.currentConnectionId = ''
            this.currentConnection = ''
            this.currentDbNode = null
            this.keyFilter = ''
            this.keysList = []
            this.currentTotalKeyNum = 0
            this.keyCursor = '0'
            this.activeKeyIndex = -1
            // 这里只清 DB 子节点; clearAll 会写 DBxx 标题, 不能作用在连接节点上
            this.$set(data, 'children', [])
            this.$Message.destroy()
            this.$Message.info('已断开连接: ' + data.title)
        })
    },
    removeConnection(data, node) {
        this.$confirm('是否要删除"' + data.title + '"的连接信息?', () => {
            Api.removeConnection({ id: data.data.id }, (res) => {
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                    return
                }
                const id = data.data.id
                const index = this.connectionTreeList.findIndex((item) => item.nodeKey === node.nodeKey)
                if (index > -1) this.connectionTreeList.splice(index, 1)
                this.$delete(this.connectionDbNums, id)
                this.$delete(this.connectionFlags, id)
                // 删的不是当前连接时, 不要顺手把当前上下文也清掉
                if (String(this.currentConnectionId) === String(id)) {
                    this.currentConnectionId = ''
                    this.currentConnection = ''
                    this.currentDbIndex = -1
                    this.currentDbNode = null
                    this.currentReadonly = false
                    this.keyFilter = ''
                    this.keysList = []
                    this.currentTotalKeyNum = 0
                    this.keyCursor = '0'
                    this.activeKeyIndex = -1
                    this.currentKey = ''
                    this.currentSelectRowData = {}
                    this.pubsubModal = false
                    this.infoModal = false
                    this.transferVisible = false
                    this.pubsubSubscribedId = ''
                }
                // 该连接下的 key 标签页一并清掉(即使删的不是当前连接)
                Object.keys(this.tabs).forEach((tabKey) => {
                    if (tabKey.indexOf(String(id) + '-') === 0) this.$delete(this.tabs, tabKey)
                })
                this.$Message.success('已删除连接: ' + data.title)
            })
        })
    },
    connectionSaveHandler() {
        if (this.formItem.title === '') {
            this.$Message.error('请填写服务器名称')
            return
        }
        // 前端先拦一道: 参数缺了就不必等服务端超时再报错
        if (this.formItem.mode === 'sentinel' && this.formItem.sentinels.trim() === '') {
            this.$Message.error('请填写至少一个哨兵地址')
            return
        }
        this.modal_loading = true
        Api.connectionSave(this.formItem, (res) => {
            this.modal_loading = false
            if (res.status !== 200) {
                this.$Message.error(res.msg)
                return
            }
            this.formItem = defaultConnectionForm()
            this.$Message.success(res.msg)
            this.connectionModal = false
            const node = {
                title: res.data.title,
                expand: false,
                loading: false,
                state: 'idle',
                action: 'dblist',
                data: res.data,
                render: this.connectionRenderFunc,
                children: []
            }
            this.connectionTreeList.push(node)
            // 按钮写着"保存并连接", 就不要只保存: 自动展开触发第一次连接
            this.$nextTick(() => {
                if (this.$refs.sidebar) this.$refs.sidebar.expandNode(node)
            })
        })
    },
    connectionTestHandler() {
        this.modal_loading = true
        Api.connectionTest(this.formItem, (res) => {
            this.modal_loading = false
            if (res.status !== 200) {
                this.$Message.error(res.msg)
            } else {
                this.$Message.success(res.msg)
            }
        })
    },
    showLoginModal() {
        this.modal_loading = false
        this.connectionModal = true
    },

    // ---- key 列表 ----
    clickEvent(node) {
        if (!node) return
        this.currentDbNode = node
        const item = node.node
        // 切换 DB 前先把选中态切过去, 否则响应回来时 getTabsKey 仍指向旧 DB
        this.currentConnectionId = item.redis_id
        this.currentDbIndex = item.db
        this.activeKeyIndex = -1
        this.keysList = []
        this.loadKeysPage(item, '0')
    },
    // 按游标逐页拉取 key, 首次只取一页; 需要更多时由用户主动加载
    loadKeysPage(item, cursor, append) {
        this.keyLoading = true
        // 快速连点不同库时, 慢响应会盖掉新库的列表, 用序号丢弃过期结果
        const seq = ++this.keyLoadSeq
        Api.connectionServer({
            id: item.redis_id,
            index: item.db,
            action: item.action,
            filter: this.keyFilter,
            cursor: cursor,
            size: this.keyPageSize
        }, (res) => {
            if (seq !== this.keyLoadSeq) return
            this.keyLoading = false
            if (!res || res.status !== 200) {
                this.$Message.error((res && res.msg) || '读取 key 列表失败')
                item.count = typeof item.count === 'number' ? item.count : 0
                this.updateDbNodeTitle(item, item.count)
                return
            }
            if (!this.tabs.hasOwnProperty(this.getTabsKey())) {
                this.$set(this.tabs, this.getTabsKey(), { keys: {} })
            }
            const payload = res.data || {}
            const grouped = payload.keys || {}
            const keys = append ? this.keysList.slice() : []
            for (const group in grouped) {
                for (let y = 0; y < grouped[group].length; y++) {
                    keys.push(grouped[group][y])
                }
            }
            // 同一批 key 只保留一份: SCAN 在 rehash 期间可能重复返回同一个 key,
            // 也避免"加载更多"追加出重复行
            const seen = {}
            this.keysList = keys.filter((k) => {
                if (seen[k]) return false
                seen[k] = true
                return true
            })
            this.keyCursor = payload.cursor || '0'
            this.currentTotalKeyNum = payload.count || this.keysList.length
            // DB 节点标题始终显示整库数量, 不要被过滤后的命中数污染
            if (!this.keyFilter.trim()) {
                item.count = this.currentTotalKeyNum
                this.updateDbNodeTitle(item, this.currentTotalKeyNum)
            }
        })
    },
    loadMoreKeys() {
        if (!this.currentDbNode || this.keyCursor === '0') return
        this.loadKeysPage(this.currentDbNode.node, this.keyCursor, true)
    },
    onKeyFilterChange() {
        // key 过滤走服务端 MATCH: 本地只筛已加载的那一页, 大库下等于没筛
        if (this.keyFilterTimer) window.clearTimeout(this.keyFilterTimer)
        this.keyFilterTimer = window.setTimeout(() => {
            this.keyFilterTimer = null
            this.reloadKeys()
        }, 320)
    },
    reloadKeys() {
        if (!this.currentDbNode) return
        this.activeKeyIndex = -1
        this.keysList = []
        this.keyCursor = '0'
        this.loadKeysPage(this.currentDbNode.node, '0')
    },
    // 刷新 DB 节点标题里的 key 数量: "DB0 (12)" -> "DB0 (88)"
    updateDbNodeTitle(item, count) {
        if (!item) return
        const total = typeof count === 'number' ? count : item.count
        if (typeof total !== 'number') return
        item.count = total
        item.title = 'DB' + item.db + ' (' + total + ')'
    },
    // 更新 DB 节点上的 key 计数; dbIndex 不传时取当前库
    updateDbKeyCount(action, dbIndex) {
        const index = typeof dbIndex === 'number' ? dbIndex : this.currentDbIndex
        const conn = this.connectionTreeList.find((item) => item.data.id === this.currentConnectionId)
        if (!conn) return
        const node = conn.children[index]
        if (node && typeof node.count === 'number') {
            node.count = action === 'add' ? node.count + 1 : node.count - 1
            if (node.count < 0) node.count = 0
            node.title = 'DB' + index + ' (' + node.count + ')'
        }
    },
    clearAll(data) {
        this.$set(data, 'children', [])
        if (data) {
            data.count = 0
            data.title = 'DB' + data.db + ' (0)'
        }
    },
    // 展开失败的统一收尾: iView 的 Tree 只有在 callback 里才收起 loading,
    // 不回调就会永远转圈, 用户以为界面卡死
    abortLoad(item, callback, msg) {
        if (item.action === 'dblist') {
            this.$set(item, 'state', 'error')
            if (msg) this.$Message.error(msg.indexOf('连接失败') === 0 ? msg : '连接失败: ' + msg)
        } else if (msg) {
            this.$Message.error(msg)
        }
        item.expand = false
        item.loading = false
        callback([])
    },
    loadData(item, callback) {
        if (item.action === 'dblist') {
            this.loadDbList(item, callback)
        } else if (item.action === 'select_db') {
            this.loadDbKeys(item, callback)
        }
    },
    loadDbList(item, callback) {
        this.$set(item, 'state', 'connecting')
        // 连接配置(只读标记 / 拓扑模式)跟 DB 列表一起问: 一次展开只发两个请求,
        // 服务监控里的 Kill / 改配按钮要靠这个标记决定是否置灰
        Api.connectionServer({ id: item.data.id, action: 'flags' }, (flags) => {
            const config = (flags && flags.status === 200 && flags.data) || {}
            this.connectionFlags = Object.assign({}, this.connectionFlags, { [item.data.id]: config })
            this.currentReadonly = !!config.readonly
        })
        Api.connectionServer({ id: item.data.id, action: item.action }, (res) => {
            if (!res || res.status !== 200) {
                this.abortLoad(item, callback, (res && res.msg) || '连接失败, 请检查服务是否可用')
                return
            }
            item.loading = false
            this.$set(item, 'state', 'online')
            this.currentConnectionId = item.data.id
            this.currentConnection = item.data.title
            const list = res.data || []
            this.$set(this.connectionDbNums, item.data.id, list.length)
            const data = list.map((count, i) => ({
                title: 'DB' + i + ' (' + count + ')',
                db: i, // dbindex
                count: count,
                selected: false,
                redis_id: item.data.id, // 继续redis_id
                action: 'select_db',
                render: this.dbRenderFunc
            }))
            callback(data)
            this.$Message.success('已连接「' + item.data.title + '」，共 ' + list.length + ' 个 DB')
        })
    },
    loadDbKeys(item, callback) {
        Api.connectionServer({
            id: item.redis_id,
            index: item.db,
            action: item.action,
            filter: this.keyFilter
        }, (res) => {
            if (!res || res.status !== 200) {
                this.abortLoad(item, callback, (res && res.msg) || '读取数据库失败')
                return
            }
            item.loading = false
            this.currentDbIndex = item.db
            this.currentConnectionId = item.redis_id
            if (!this.tabs.hasOwnProperty(this.getTabsKey())) {
                this.$set(this.tabs, this.getTabsKey(), { keys: {} })
            }
            this.updateDbNodeTitle(item, res.data.length)
            const data = []
            for (const group in res.data) {
                const keys = res.data[group]
                const children = []
                if (keys.length > 1 || keys[0] !== group) {
                    for (let y = 0; y < keys.length; y++) {
                        children.push({
                            title: keys[y],
                            group: group,
                            index: item.db,
                            redis_id: item.redis_id,
                            render: this.keyRenderFunc,
                            action: 'get_value'
                        })
                    }
                }
                const node = { title: group, redis_id: item.redis_id, action: 'get_value', index: item.db }
                if (children.length > 0) {
                    node.children = children
                    node.action = 'group'
                } else {
                    node.render = this.keyRenderFunc
                }
                data.push(node)
            }
            callback(data)
        })
    },
    // DB 节点的自定义渲染: 点击标题切库, hover 出现 添加/清空/更多 按钮
    dbRenderFunc(h, { root, node, data }) {
        return h('span', {
            class: 'node-row',
            // 右键整行打开完整 DB 菜单; 按钮上的点击也能打开同一菜单
            on: { contextmenu: (event) => this.openDbContextMenu(event, { root, node, data }) }
        }, [
            h('span', {
                class: 'node-label',
                // 整个 DB 名称区域都可点, 不用精确点到文字
                on: { click: () => this.clickEvent(node) }
            }, [
                h('Icon', { props: { type: 'md-albums' } }),
                h('span', { attrs: { title: data.title } }, data.title)
            ]),
            h('span', { class: 'node-actions' }, [
                h('Button', {
                    attrs: { title: '添加新数据' },
                    props: Object.assign({}, this.buttonProps, { icon: 'md-add' }),
                    on: { click: () => this.showAddKey(data, { root, node, data }) }
                }),
                h('Button', {
                    attrs: { title: '清空数据库' },
                    class: 'danger',
                    props: Object.assign({}, this.buttonProps),
                    on: { click: () => this.flushDb(data) }
                }, [
                    h('span', { class: 'rdm-broom', domProps: { innerHTML: broomSvg } })
                ]),
                h('Button', {
                    attrs: { title: '更多操作' },
                    props: Object.assign({}, this.buttonProps, { icon: 'md-more' }),
                    on: { click: (event) => this.openDbContextMenu(event, { root, node, data }) }
                })
            ])
        ])
    },
    // 打开 DB 菜单。右键用光标位置, 点击"更多"则贴着按钮下沿弹出
    openDbContextMenu(event, payload) {
        if (!event || !payload || !payload.data) return
        event.preventDefault()
        event.stopPropagation()
        const data = payload.data
        const conn = this.connectionTreeList.find((item) => item.data.id === data.redis_id)
        const flags = this.connectionFlags[data.redis_id]
        let x = event.clientX
        let y = event.clientY
        if (event.type !== 'contextmenu' && event.currentTarget && event.currentTarget.getBoundingClientRect) {
            const rect = event.currentTarget.getBoundingClientRect()
            x = rect.left
            y = rect.bottom + 4
        }
        this.dbMenu = {
            visible: true,
            x: x || 0,
            y: y || 0,
            data: data,
            node: payload.node,
            root: payload.root,
            connection: conn ? conn.data.title : (this.currentConnection || ''),
            readonly: flags ? !!flags.readonly : (this.currentConnectionId === data.redis_id ? this.currentReadonly : false)
        }
    },
    closeDbContextMenu() {
        this.dbMenu = Object.assign({}, this.dbMenu, { visible: false })
    },
    // 把当前上下文切到目标 DB, 菜单里的导出/导入/清空才不会作用在上一个库
    activateDbContext(data) {
        const conn = this.connectionTreeList.find((item) => item.data.id === data.redis_id)
        this.currentConnectionId = data.redis_id
        this.currentDbIndex = data.db
        if (conn) this.currentConnection = conn.data.title
        const flags = this.connectionFlags[data.redis_id] || {}
        this.currentReadonly = !!flags.readonly
    },
    onDbMenuSelect(action) {
        const menu = this.dbMenu
        this.closeDbContextMenu()
        if (!menu.data || !menu.node) return
        const data = menu.data
        const node = menu.node
        const writeActions = ['add', 'import', 'flush']
        if (menu.readonly && writeActions.indexOf(action) > -1) {
            this.$Message.error('当前连接为只读模式, 不能执行写操作')
            return
        }
        switch (action) {
            case 'open':
                this.activateDbContext(data)
                this.clickEvent(node)
                break
            case 'refresh':
                this.activateDbContext(data)
                this.currentDbNode = node
                this.reloadKeys()
                break
            case 'add':
                this.activateDbContext(data)
                this.clickEvent(node)
                this.showAddKey(data, { root: menu.root, node, data })
                break
            case 'export':
                this.activateDbContext(data)
                this.clickEvent(node)
                this.openExportPanel('')
                this.transferFilter = ''
                break
            case 'import':
                this.activateDbContext(data)
                this.clickEvent(node)
                this.openImportPanel()
                break
            case 'copy':
                // $copyText 内部已按成功/失败给出提示, 这里不重复弹
                this.$copyText('DB' + data.db)
                break
            case 'flush':
                this.activateDbContext(data)
                this.flushDb(data)
                break
        }
    },
    showAddKey(data, handleData) {
        this.newValue.db = data.db
        this.newValue.redis_id = data.redis_id
        this.newValue.key = ''
        this.newValue.keyorscore = ''
        this.newValue.data = ''
        this.addKeyModal = true
        this.currentHandleNodeData = handleData
    },
    flushDb(data) {
        this.$confirm('是否要清空 "' + (this.currentConnection || '') + ' / DB(' + data.db + ')" 数据库? 该操作不可撤销。', () => {
            Api.flushDB({ id: data.redis_id, index: data.db }, (res) => {
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                    return
                }
                this.currentConnectionId = data.redis_id
                this.currentDbIndex = data.db
                this.clearAll(data)
                this.clearCurrentTabs()
                this.keysList = []
                this.currentTotalKeyNum = 0
                this.keyCursor = '0'
                this.$Message.success(res.msg)
            })
        })
    },
    keyRenderFunc(h, { root, node, data }) {
        return h('span', { class: 'node-row' }, [
            h('span', {
                class: 'node-label',
                on: {
                    click: () => {
                        this.cliOpen = false
                        this.selectChange([data])
                    }
                }
            }, [
                h('Icon', { props: { type: 'md-key' } }),
                h('span', { attrs: { title: data.title } }, this.smllKey(data.title))
            ]),
            h('span', { class: 'node-actions' }, [
                h('Button', {
                    attrs: { title: '删除键' },
                    class: 'danger',
                    props: Object.assign({}, this.buttonProps, { icon: 'md-close' }),
                    on: {
                        click: () => {
                            this.removeKey(data.title, () => {
                                this.remove(root, node, data)
                                this.updateDbKeyCount('sub')
                            })
                        }
                    }
                })
            ])
        ])
    },
    remove(root, node, data) {
        const parentKey = root.find((el) => el === node).parent
        const parent = root.find((el) => el.nodeKey === parentKey).node
        const index = parent.children.indexOf(data)
        if (index > -1) parent.children.splice(index, 1)
    },
    append(data, param, action) {
        if (action !== 'addkey') return
        const children = data.children || []
        children.push({
            title: param.key,
            redis_id: param.id,
            action: 'get_value',
            selected: false,
            index: param.index,
            render: this.keyRenderFunc
        })
        this.$set(data, 'children', children)
    },

    // ---- 标签页 ----
    getTabsKey() {
        return this.currentConnectionId + '-' + this.currentDbIndex
    },
    currentTabKeys() {
        const tab = this.tabs[this.getTabsKey()]
        return (tab && tab.keys) || {}
    },
    hasTabs() {
        return this.currentConnectionId !== '' && this.currentDbIndex > -1 && !this.isEmptyObj(this.currentTabKeys())
    },
    selectKey(index, key) {
        this.activeKeyIndex = index
        this.selectChange([{
            title: key,
            index: this.currentDbIndex,
            redis_id: this.currentConnectionId,
            action: 'get_value'
        }])
    },
    selectChange(nodes) {
        if (!nodes || nodes.length === 0) return
        const node = nodes[0]
        // 树/列表选中态交给数据驱动, 不再直接改 DOM 节点样式
        const found = this.keysList.indexOf(node.title)
        if (found > -1) this.activeKeyIndex = found
        if (node.action !== 'get_value') return

        this.currentLoadingKey = node.title
        this.currentConnectionId = node.redis_id
        this.currentDbIndex = node.index
        if (!this.tabs[this.getTabsKey()]) {
            this.$set(this.tabs, this.getTabsKey(), { keys: {} })
        }
        this.pubsubModal = false
        this.infoModal = false
        const key = node.title
        const tabKeys = this.tabs[this.getTabsKey()].keys
        const isDesktop = this.isQtWebView()
        const needLoad = isDesktop ? (this.currentKey !== key || !tabKeys[key]) : !Object.keys(tabKeys).includes(key)
        if (needLoad) {
            if (node.prefix) this.currentTitle = node.prefix
            this.keyLoading = true
            Api.connectionServer({
                id: node.redis_id,
                index: node.index,
                action: node.action,
                key: key
            }, (res) => {
                this.keyLoading = false
                if (res.status === 5000) {
                    this.$Message.error(res.msg)
                    return
                }
                if (res.status === 5001) {
                    this.deleteTabKey(key)
                    return
                }
                this.currentDbIndex = node.index
                this.currentConnectionId = node.redis_id
                if (typeof this.tabs[this.getTabsKey()] === 'undefined') {
                    this.$set(this.tabs, this.getTabsKey(), { keys: {} })
                }
                this.$set(this.tabs[this.getTabsKey()].keys, key, res.data)
            })
        }
        this.currentKey = key
        this.currentSelectRowData = {}
    },
    handleTabRemove(key) {
        this.deleteTabKey(key)
    },
    deleteTabKey(key) {
        const tab = this.tabs[this.getTabsKey()]
        if (!tab || !tab.keys) return
        this.$delete(tab.keys, key)
        if (this.currentKey === key) {
            this.currentKey = Object.keys(tab.keys)[0] || ''
            // 最后一个 key 关闭后回到默认的服务监控面板
            if (this.currentKey === '' && !this.pubsubModal && !this.transferVisible) {
                this.infoModal = true
            }
        }
    },
    clearCurrentTabs() {
        const tab = this.tabs[this.getTabsKey()]
        if (tab) this.$set(tab, 'keys', {})
        this.contentPages = {}
        this.currentSelectRowData = {}
        this.activeKeyIndex = -1
        this.currentKey = ''
    },

    // ---- 集合内容分页 ----
    // 每页的翻页游标保存在 contentPages[key] 里。
    // SCAN 族的结果是无序随机的, 不能用"跳过前 N 个"来翻页(会重复/漏数据),
    // 所以翻下一页靠锚点(上一页最后一条), 翻上一页靠回退历史游标。
    contentPager(key) {
        if (!this.contentPages[key]) this.$set(this.contentPages, key, { history: [] })
        return this.contentPages[key]
    },
    resetContentPager(key) {
        this.$set(this.contentPages, key, { history: [] })
    },
    // 按页拉取集合内容: 分页与检索都在服务端完成, 不用把整个 list/hash 搬到浏览器
    loadKeyPage(key, page, opts) {
        if (!key) return
        const options = opts || {}
        const data = this.currentTabKeys()[key]
        const curPage = (data && data.current) || 1
        const pager = this.contentPager(key)
        let anchor = ''
        if (options.anchor !== undefined) {
            anchor = options.anchor
        } else if (page > 1) {
            // 下一页: 上一页返回的锚点; 上一页: 历史里记录的锚点
            anchor = page === curPage + 1 ? ((data && data.anchor) || '') : (pager.history[page - 2] || '')
        }
        this.keyLoading = true
        this.currentLoadingKey = key
        Api.connectionServer({
            id: this.currentConnectionId,
            index: this.currentDbIndex,
            action: 'get_value',
            key: key,
            current: page,
            search: this.searchKey,
            anchor: anchor,
            anchorKey: key
        }, (res) => {
            this.keyLoading = false
            if (res.status === 5000) {
                this.$Message.error(res.msg)
                return
            }
            if (res.status === 5001) {
                this.deleteTabKey(key)
                return
            }
            if (!this.tabs[this.getTabsKey()]) {
                this.$set(this.tabs, this.getTabsKey(), { keys: {} })
            }
            const fresh = res.data || {}
            // 服务端可能因为数据变少回落了页码, 以它返回的为准
            fresh.current = fresh.current || page
            if (page > curPage) {
                pager.history.push(anchor)
            } else if (page < curPage) {
                pager.history.pop()
            }
            // 翻页是连点的常见场景, 用序号丢掉过期响应
            const seq = ++this.contentLoadSeq
            this.$nextTick(() => {
                if (seq !== this.contentLoadSeq) return
                this.$set(this.tabs[this.getTabsKey()].keys, key, fresh)
            })
        })
    },
    changePage(page, data, key) {
        if (!data || data.current === page) return
        // 切换页时清掉上一页的选中行, 避免删除操作作用到别的行的数据
        this.currentSelectRowData = {}
        this.loadKeyPage(key, page)
    },
    // 检索: 命中结果由服务端全量计算, 前端只管展示总数与分页
    applySearch(key) {
        this.resetContentPager(key)
        this.loadKeyPage(key, 1, { anchor: '' })
    },
    // 检索输入去抖: 输入停顿再打后端, 避免每敲一个字符发一次全量扫描
    onSearchChange(key, val) {
        if (!key) return
        this.searchKey = val === undefined ? this.searchKey : val
        if (this.searchTimers[key]) window.clearTimeout(this.searchTimers[key])
        this.searchTimers[key] = window.setTimeout(() => {
            this.searchTimers[key] = null
            this.applySearch(key)
        }, 320)
    },
    // 数据变更后重新拉当前页; 命中变少导致页码越界时, 退到最后一页
    reloadContentPage(key, data, type, page) {
        const curTotal = (data && data.count) || 0
        let target = page
        if (type && curTotal > 0) {
            const guess = Math.max(0, curTotal - 1)
            const last = Math.max(1, Math.ceil(guess / this.pageSize))
            if (target > last) target = last
        }
        if (target !== ((data && data.current) || 1)) this.resetContentPager(key)
        this.loadKeyPage(key, target)
    },

    // ---- 写操作 ----
    flushKey(key) {
        this.buttonLoading = true
        const cur = this.currentTabKeys()[key] || {}
        Api.connectionServer({
            id: this.currentConnectionId,
            index: this.currentDbIndex,
            action: 'get_value',
            key: key,
            current: cur.current || 1,
            search: this.searchKey,
            anchor: cur.anchor || '',
            anchorKey: key
        }, (res) => {
            this.buttonLoading = false
            if (res.status === 5000) {
                this.$Message.error(res.msg)
                return
            }
            if (res.status === 5001) {
                this.deleteTabKey(key)
                // key 已不存在于服务端, 列表里也一并摘掉, 别留个点不开的行
                const index = this.keysList.indexOf(key)
                if (index > -1) {
                    this.keysList.splice(index, 1)
                    if (this.activeKeyIndex === index) this.activeKeyIndex = -1
                    this.updateDbKeyCount('sub')
                    if (this.currentTotalKeyNum > 0) this.currentTotalKeyNum--
                }
                return
            }
            this.$set(this.tabs[this.getTabsKey()].keys, key, res.data)
            this.currentKey = key
        })
    },
    getRowData(data, index, key, tabData) {
        // zset 的 fullValue 是 {value, score}, stream 是字段数组;
        // 先归一化成编辑器能直接用的字符串, 不能再用 data.fullValue 覆盖回去
        let fullValue = data.fullValue
        if (Array.isArray(fullValue)) {
            fullValue = fullValue.join('\n')
        } else if (fullValue && typeof fullValue === 'object') {
            fullValue = fullValue.value
        }
        // 选中行不能按下标记: 翻页/检索后下标对应的已经是另一条数据,
        // 删除和修改就会作用到看不见的那一行上
        this.currentSelectRowData = {
            value: fullValue,
            key: data.key,
            oldValue: fullValue,
            index: index,
            rowKey: data.key, // hash/stream 的 field/id, zset 的分数
            score: data.key, // zset 原有分值, 修改时用
            tabKey: key,
            type: (tabData && tabData.type) || '',
            page: (tabData && tabData.current) || 1
        }
    },
    removeRow(key, data) {
        // list / set 的行没有 field, 用 tabKey 判断"是否选中"
        const row = this.currentSelectRowData
        if (!row || !row.tabKey) {
            this.$Message.error('请先在表格中选择一行')
            return
        }
        this.buttonLoading = true
        const type = data.type
        // hash/stream 靠 field/id 定位, 其余类型靠值本身
        let delValue
        if (type === 'hash' || type === 'stream') {
            delValue = row.rowKey
        } else if (type === 'zset') {
            delValue = row.value
        } else {
            delValue = row.oldValue
        }
        Api.removeRow({
            key: key,
            data: delValue,
            rowkey: row.rowKey,
            type: type,
            id: this.currentConnectionId,
            index: this.currentDbIndex
        }, (res) => {
            this.buttonLoading = false
            if (res.status !== 200) {
                this.$Message.error(res.msg)
                return
            }
            this.currentSelectRowData = {}
            this.$Message.success(res.msg)
            // 不在本地摘数据: 删掉一条后这一页的补位、总数、命中数都要服务端重算,
            // 本地拼出来的列表和真实数据一定会走偏
            this.reloadContentPage(key, data, type, (data && data.current) || 1)
        })
    },
    addRow(key, data) {
        this.addRowModal = true
        this.rowValue.key = key
        this.rowValue.data = data
        // 弹窗提交时要靠类型分支校验(比如 zset 的分值), 顺手带上
        this.$set(this.rowValue, 'type', data.type)
        this.rowValue.newRowValue = ''
        this.rowValue.newRowKey = ''
    },
    setTTL(key, data) {
        this.ttlModal = true
        this.ttlValue.key = key
        this.ttlValue.data = data
    },
    // 行内容 / TTL / 增行的写操作: 先落库, 成功后再动本地状态。
    // 之前是"先改内存再请求", 服务端一报错(只读、字段冲突、类型不支持)界面就和真实数据对不上。
    updateValue(key, data, action) {
        // 类型可能来自行数据本身、行编辑缓冲或当前标签页, 依次兜底
        const tabData = this.currentTabKeys()[key] || {}
        const type = data.type || (data.data && data.data.type) || tabData.type || ''
        const selectRow = this.currentSelectRowData
        let newRowValue = data.newRowValue
        let newRowKey = data.newRowKey
        let rowKey = null // hash 的 field
        let score = null // zset 的分值
        let oldScore = null

        if (action === 'ttl') {
            const ttl = Number(data.ttl)
            if (!isFinite(ttl) || ttl < -1) {
                this.$Message.error('TTL 只能是 -1(永不过期) 或不小于 0 的秒数')
                return
            }
        }

        if (action === 'updateRowValue') {
            // list / set 的行没有 field, 只有 value, 不能拿 key 判断是否选中
            if (!selectRow || !selectRow.tabKey) {
                this.$Message.error('请先在表格中选择一行')
                return
            }
            if (type === 'stream') {
                this.$Message.error('Stream 类型不支持修改')
                return
            }
            if (selectRow.value === undefined || selectRow.value === null) {
                this.$Message.error('请设置要修改的内容')
                return
            }
            newRowValue = selectRow.value
            if (type === 'hash') {
                rowKey = selectRow.rowKey
            } else if (type === 'zset') {
                // zset 行的 key 是分值: 修改时成员不变, 分值以选中的原值为准
                rowKey = selectRow.value
                score = selectRow.rowKey
                oldScore = selectRow.rowKey
            } else if (type === 'set') {
                // set 靠"删旧值再写新值"实现, 旧值必须一起带上
                rowKey = selectRow.oldValue
            } else if (type === 'list') {
                rowKey = selectRow.index
            }
        }

        if (action === 'addrow') {
            const rows = (data.data && data.data.data) || []
            if (type === 'zset') {
                if (newRowKey === '' || newRowKey === null || newRowKey === undefined || isNaN(Number(newRowKey))) {
                    this.$Message.error('请填写分值, 只能是数字')
                    return
                }
                for (let i = 0; i < rows.length; i++) {
                    if (String(rows[i].value) === String(data.newRowValue)) {
                        this.$Message.error('已存在相同的值')
                        return
                    }
                }
                score = String(newRowKey)
            } else if (type === 'hash') {
                if (!newRowKey) {
                    this.$Message.error('请填写 field 名称')
                    return
                }
                rowKey = newRowKey
            } else if (type === 'stream') {
                if (data.newRowValue.split('\n').length % 2 === 1) {
                    this.$Message.error('Stream 的字段与值必须成对填写')
                    return
                }
                score = newRowKey
            }
        }

        this.buttonLoading = true
        Api.updateKey({
            key: key,
            data: type === 'string' && action === 'value' ? data.data : newRowValue,
            type: type,
            ttl: Number(data.ttl),
            action: action,
            rowkey: type === 'list' ? rowKey : (rowKey || oldScore),
            score: score,
            id: this.currentConnectionId,
            index: this.currentDbIndex
        }, (res) => {
            this.buttonLoading = false
            if (res.status !== 200) {
                this.$Message.error(res.msg)
                return
            }
            this.addRowModal = false
            this.ttlModal = false
            this.$Message.success(res.msg)
            if (action === 'ttl' && data) {
                // 工具条上的 TTL 是本地值, 落库成功后要同步, 否则还显示旧值
                this.$set(data, 'ttl', Number(data.ttl))
            }
            if (action === 'value') return
            this.currentSelectRowData = {}
            const page = (data && data.current) || 1
            if (action === 'addrow') {
                // 新行落在末页, 跳过去让用户直接看到结果
                const expect = (data.count || 0) + 1
                const lastPage = Math.max(1, Math.ceil(expect / this.pageSize))
                this.resetContentPager(key)
                this.loadKeyPage(key, lastPage)
                return
            }
            // 修改后重新拉当前页: 检索命中集合可能变化, 本地拼的数据一定会走偏
            this.reloadContentPage(key, data, type, page)
        })
    },
    addNewKey(value, type) {
        this.modal_loading = true
        const param = {
            key: value.key,
            data: value.data,
            type: type,
            rowKey: type === 'zset' ? Number(value.keyorscore) : value.keyorscore,
            id: value.redis_id,
            index: value.db
        }
        Api.addKey(param, (res) => {
            this.currentConnectionId = value.redis_id
            this.currentDbIndex = value.db
            this.modal_loading = false
            if (typeof this.tabs[this.getTabsKey()] === 'undefined') {
                this.$set(this.tabs, this.getTabsKey(), { keys: {} })
            }
            if (res.status !== 200) {
                this.$Message.error(res.msg)
                return
            }
            this.$Message.success(res.msg)
            this.addKeyModal = false
            // 过滤态下不能把新 key 硬塞进列表: 列表里现在只有匹配的 key,
            // 直接 push 会出现"搜 a 却列出 b"的错位。重新拉一次列表最稳。
            if (this.keyFilter.trim() !== '') {
                this.reloadKeys()
                this.currentHandleNodeData = {}
                return
            }
            // 已存在的 key 只是被覆盖写入, 不应重复加行, 也不该抬总数
            const existed = this.keysList.indexOf(param.key) > -1
            if (!existed) {
                this.keysList.push(param.key)
                this.keyFilter = ''
                this.currentTotalKeyNum++
            }
            const handleData = this.currentHandleNodeData && this.currentHandleNodeData.data
            if (handleData && handleData.expand) {
                this.append(this.currentHandleNodeData.data, param, 'addkey')
            }
            this.currentHandleNodeData = {}
            if (!existed) this.updateDbKeyCount('add')
        })
    },
    removeKey(key, callback) {
        this.$confirm('是否要删除"' + key + '"吗?', () => {
            this.buttonLoading = true
            Api.removeKey({ key: key, id: this.currentConnectionId, index: this.currentDbIndex }, (res) => {
                this.buttonLoading = false
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                    return
                }
                this.handleTabRemove(key)
                if (callback) callback()
                const index = this.keysList.indexOf(key)
                if (index > -1) this.keysList.splice(index, 1)
                this.updateDbKeyCount('sub')
                // 删掉的是当前库的 key, 列表头的总数也要跟着走
                if (this.currentTotalKeyNum > 0) this.currentTotalKeyNum--
                this.activeKeyIndex = -1
            })
        })
    },
    renameKey(key) {
        if (typeof key !== 'object') {
            this.renameModal = true
            this.renameValue.old = key
            this.renameValue.new = ''
            return
        }
        // 弹窗回传的是它自己那份输入, 以回传值为准; 没回传时退回本地状态
        const oldKey = key.old !== undefined ? key.old : this.renameValue.old
        const newKey = key.new !== undefined ? key.new : this.renameValue.new
        if (!newKey) {
            this.$Message.error('请输入新的 key 名称')
            return
        }
        Api.renameKey({
            id: this.currentConnectionId,
            index: this.currentDbIndex,
            key: oldKey,
            newKey: newKey
        }, (res) => {
            if (res.status !== 200) {
                this.$Message.error(res.msg)
                return
            }
            this.renameModal = false
            const index = this.keysList.indexOf(oldKey)
            if (index > -1) this.keysList.splice(index, 1, newKey)
            const tab = this.tabs[this.getTabsKey()]
            if (tab && tab.keys && tab.keys[oldKey]) {
                const value = tab.keys[oldKey]
                this.$delete(tab.keys, oldKey)
                this.$set(tab.keys, newKey, value)
                if (this.currentKey === oldKey) this.currentKey = newKey
            }
            if (index > -1) this.selectKey(index, newKey)
            this.renameValue = { old: '', new: '' }
        })
    },
    showMoveKeyModal(key) {
        this.moveKey.modal = true
        this.moveKey.key = key
        this.moveKey.db = -1
    },
    moveKeyOk() {
        if (this.moveKey.db < 0) {
            this.$Message.error('请选择目标DB')
            return
        }
        if (this.moveKey.db === this.currentDbIndex) {
            this.$Message.error('目标库与当前库相同')
            return
        }
        this.modal_loading = true
        Api.moveKey({
            id: this.currentConnectionId,
            index: this.currentDbIndex,
            key: this.moveKey.key,
            todb: this.moveKey.db
        }, (data) => {
            this.modal_loading = false
            if (data.status !== 200) {
                this.$Message.error(data.msg)
                return
            }
            // 移走后当前库已无此 key, 同步移除标签与列表项
            const movedKey = this.moveKey.key
            this.handleTabRemove(movedKey)
            const index = this.keysList.indexOf(movedKey)
            if (index > -1) {
                this.keysList.splice(index, 1)
                this.updateDbKeyCount('sub')
                if (this.currentTotalKeyNum > 0) this.currentTotalKeyNum--
            }
            // 目标库多了一个 key, 节点计数同步 +1, 否则要重新展开才准
            this.updateDbKeyCount(1, this.moveKey.db)
            this.moveKey.modal = false
            this.moveKey.db = -1
            this.moveKey.key = ''
            this.$Message.success(data.msg)
        })
    },
    // 统一的危险操作确认: iView Modal + 回调, 桌面端直接执行
    $confirm(text, onOk) {
        if (this.isQtWebView()) {
            onOk()
            return
        }
        this.confirmModalText = text
        this.confirmModal = true
        this.confirmModalEvent = () => {
            this.confirmModal = false
            onOk()
        }
    }
    }
}
