// 导出 / 导入: 状态在这里, 界面在 overlays/TransferOverlay.vue
// 导出走服务端 DUMP / DUMP 原生载荷, 浏览器只负责下载或展示
import Api from '../../api'

// 下载一段文本: Blob + a[download], 不依赖后端多开一个下载路由
function downloadText(filename, text) {
    const blob = new window.Blob([text], { type: 'application/json;charset=utf-8' })
    const url = window.URL.createObjectURL(blob)
    const link = window.document.createElement('a')
    link.href = url
    link.download = filename
    window.document.body.appendChild(link)
    link.click()
    window.document.body.removeChild(link)
    // 立刻 revoke 在部分浏览器上会让下载中断, 给一个短延迟
    window.setTimeout(() => window.URL.revokeObjectURL(url), 1000)
}

// 文件名里不能出现路径分隔符和冒号
function safeName(text) {
    return String(text || 'db').replace(/[\\/:*?"<>|]/g, '_').slice(0, 60)
}

export default {
    methods: {
        // 打开导出浮层。key 为空表示按当前过滤条件导出整个 DB
        openExportPanel(key) {
            if (this.currentConnectionId === '') {
                this.$Message.error('请先连接并选择一个 DB')
                return
            }
            // 工作区浮层互斥: 打开导入导出前先收掉发布订阅/服务监控
            this.pubsubModal = false
            this.infoModal = false
            this.transferMode = 'export'
            this.transferKey = key || ''
            this.transferResult = ''
            this.transferPreview = null
            this.transferFormat = 'json'
            this.transferFilter = this.keyFilter || ''
            this.transferVisible = true
        },
        openImportPanel() {
            if (this.currentConnectionId === '') {
                this.$Message.error('请先连接并选择一个 DB')
                return
            }
            this.pubsubModal = false
            this.infoModal = false
            this.transferMode = 'import'
            this.transferKey = ''
            this.transferContent = ''
            this.transferResult = ''
            this.transferPreview = null
            this.transferFormat = 'json'
            this.transferTargetDb = this.currentDbIndex
            this.transferOverwrite = false
            this.transferVisible = true
            this.transferFileName = ''
        },
        // 执行导出。format 为 'json' 时导出的是可读结构, 'rdb' 时是原生 DUMP 载荷
        runExport() {
            const params = {
                id: this.currentConnectionId,
                index: this.currentDbIndex,
                key: this.transferKey,
                filter: this.transferKey ? '' : (this.transferFilter || '')
            }
            this.transferLoading = true
            const done = (res) => {
                this.transferLoading = false
                if (!res || res.status !== 200) {
                    this.$Message.error((res && res.msg) || '导出失败')
                    return
                }
                this.transferResult = JSON.stringify(res.data, null, 2)
                this.$Message.success(res.msg)
            }
            if (this.transferFormat === 'rdb') {
                Api.exportRDB(params, done)
                return
            }
            Api.dumpKey(params, done)
        },
        downloadExport() {
            if (!this.transferResult) return
            const stamp = new Date().toISOString().slice(0, 19).replace(/[:T]/g, '-')
            const base = this.transferKey
                ? safeName(this.transferKey)
                : 'db' + this.currentDbIndex + '-' + safeName(this.transferFilter || 'all')
            const ext = this.transferFormat === 'rdb' ? 'rdb.json' : 'json'
            downloadText(base + '-' + stamp + '.' + ext, this.transferResult)
        },
        copyExport() {
            if (!this.transferResult) return
            this.$copyText(this.transferResult)
        },
        onImportFile(event) {
            const file = event.target.files && event.target.files[0]
            if (!file) return
            this.transferFileName = file.name
            const ext = (file.name.split('.').pop() || '').toLowerCase()
            // .rdb.json 结尾的按原生载荷处理
            this.transferFormat = file.name.endsWith('.rdb.json') ? 'rdb' : 'json'
            const reader = new window.FileReader()
            reader.onload = () => {
                this.transferContent = String(reader.result || '')
                // 文件读完立刻给一次预览, 用户不用再点一下才知道会发生什么
                this.previewImport()
            }
            reader.onerror = () => this.$Message.error('读取文件失败')
            reader.readAsText(file)
            // 清空以便重复选择同一个文件
            event.target.value = ''
            if (ext === 'json' || ext === 'rdb') return
        },
        previewImport() {
            if (!this.transferContent.trim()) {
                this.$Message.error('请先粘贴导入内容或选择文件')
                return
            }
            this.transferLoading = true
            this.transferPreview = null
            if (this.transferFormat === 'rdb') {
                // 原生载荷没法列出每个 key 的落库动作(结构在二进制里), 只做格式校验
                Api.importPreview({
                    id: this.currentConnectionId,
                    todb: this.transferTargetDb,
                    content: this.transferContent
                }, () => {
                    this.transferLoading = false
                    this.transferResult = ''
                    this.transferPreview = { native: true }
                })
                return
            }
            Api.importPreview({
                id: this.currentConnectionId,
                todb: this.transferTargetDb,
                content: this.transferContent,
                overwrite: this.transferOverwrite ? '1' : '0'
            }, (res) => {
                this.transferLoading = false
                if (!res || res.status !== 200) {
                    this.$Message.error((res && res.msg) || '预览失败')
                    return
                }
                this.transferPreview = res.data
            })
        },
        // 切换目标库或覆盖策略后要重新预览: 明细里的 create/skip 会变
        onImportOptionChange() {
            if (this.transferContent.trim()) this.previewImport()
        },
        runImport() {
            if (!this.transferContent.trim()) {
                this.$Message.error('请先粘贴导入内容或选择文件')
                return
            }
            const params = {
                id: this.currentConnectionId,
                todb: this.transferTargetDb,
                content: this.transferContent
            }
            this.transferLoading = true
            const done = (res) => {
                this.transferLoading = false
                if (!res || res.status !== 200) {
                    this.$Message.error((res && res.msg) || '导入失败')
                    return
                }
                this.transferResult = this.summarize(res)
                this.$Message.success(res.msg)
                // 落在当前库时列表必须刷新, 否则用户看到的是导入前的样子
                if (this.transferTargetDb === this.currentDbIndex) this.reloadKeys()
                this.refreshDbCount(this.transferTargetDb)
            }
            if (this.transferFormat === 'rdb') {
                Api.importRDB(params, done)
                return
            }
            params.overwrite = this.transferOverwrite ? '1' : '0'
            Api.importKeys(params, done)
        },
        // 导入结果里失败的 key 要摊开给用户看, 不能只报个总数
        summarize(res) {
            const data = res.data || {}
            const lines = [res.msg]
            if (data.failures && data.failures.length > 0) {
                lines.push('', '失败明细:')
                data.failures.forEach((item) => lines.push('  ' + item))
            }
            if (data.skippedKeys && data.skippedKeys.length > 0) {
                lines.push('', '已跳过的已存在 key: ' + data.skippedKeys.join(', '))
            }
            return lines.join('\n')
        },
        // 重新数目标 DB 的 key 数量并写回树节点
        refreshDbCount(dbIndex) {
            const conn = this.connectionTreeList.find((item) => item.data.id === this.currentConnectionId)
            if (!conn) return
            Api.connectionServer({ id: this.currentConnectionId, action: 'dblist' }, (res) => {
                if (!res || res.status !== 200) return
                const list = res.data || []
                const node = conn.children[dbIndex]
                if (node && typeof list[dbIndex] === 'number') {
                    this.updateDbNodeTitle(node, list[dbIndex])
                }
            })
        }
    }
}
