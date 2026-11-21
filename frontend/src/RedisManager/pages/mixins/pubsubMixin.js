// 发布订阅: 频道列表走 HTTP, 消息推送走 websocket。
// 服务端只把 websocket 上的连接当订阅者, 所以前端必须先订阅, 否则一条消息都收不到。
import Api from '../../api'
import { withApiToken, pubsubSocketUrl } from '../utils/session'

export default {
    methods: {
        // 桌面端走 astilectron 消息通道, 浏览器端走 websocket
        channelWs() {
            if (!window.require) {
                this.bindPubSubSocket()
                return
            }
            window.astilectron.onMessage((message) => {
                const id = message.id + ''
                if (!this.chanMegs.hasOwnProperty(id)) this.$set(this.chanMegs, id, [])
                this.chanMegs[id].unshift(this.formatPubSubMessage(message))
                this.chanMegs = Object.assign({}, this.chanMegs)
            })
        },
        formatPubSubMessage(message) {
            return '[ ' + message.time + ' ]  收到频道(' + message.channel + ') 的消息:  ' + message.data
        },
        pushPubSubMessage(message) {
            const id = message.id + ''
            if (!this.chanMegs.hasOwnProperty(id)) this.$set(this.chanMegs, id, [])
            this.chanMegs[id].unshift(this.formatPubSubMessage(message))
            this.chanMegs = Object.assign({}, this.chanMegs)
        },
        // 订阅用的 websocket: 断线后自动重连, 并把当前连接重新订阅上
        bindPubSubSocket() {
            const ws = window.$websocket
            if (!ws) return
            ws.onmessage = (event) => {
                let message
                try {
                    message = JSON.parse(event.data)
                } catch (e) {
                    return
                }
                if (!message || typeof message !== 'object') return
                // 服务端对 WS 请求的回执: 订阅请求会带回频道列表(data 为数组)。
                // 这里只更新列表, 绝不能再发起 loadPubSubChannels, 否则回执->请求->回执死循环。
                if (typeof message.channel !== 'string') {
                    if (message.status === 200 && Array.isArray(message.data)) {
                        this.channels = message.data
                    }
                    return
                }
                this.$Message.destroy()
                this.$Message.success('发送到channel:' + this.activeChannel() + '的消息成功')
                this.pushPubSubMessage(message)
            }
            // 服务重启/网络抖动时, 原生 WS 会就此变成半死状态: 后续 send 全部静默失败
            ws.onclose = () => this.schedulePubSubReconnect()
            // onerror 之后一定会有 onclose, 这里只确保不抛出到控制台
            ws.onerror = () => {}
        },
        schedulePubSubReconnect() {
            if (this.pubsubReconnectTimer) return
            const delay = Math.min(1000 * Math.pow(2, this.pubsubRetry), 15000)
            this.pubsubRetry++
            this.pubsubReconnectTimer = window.setTimeout(() => {
                this.pubsubReconnectTimer = null
                this.reconnectPubSubSocket()
            }, delay)
        },
        reconnectPubSubSocket() {
            if (this.isQtWebView()) return
            try {
                window.$websocket = new WebSocket(pubsubSocketUrl())
            } catch (e) {
                this.schedulePubSubReconnect()
                return
            }
            window.$websocket.onopen = () => {
                this.pubsubRetry = 0
                // 重连后服务端的订阅状态已失效, 重新订阅当前连接
                if (this.currentConnectionId !== '') this.resubscribePubSub()
            }
            this.bindPubSubSocket()
        },
        resubscribePubSub() {
            // 重连后服务端订阅状态已丢, 清掉本地标记重新订阅
            this.pubsubSubscribedId = ''
            this.ensurePubSubSubscribed()
            if (this.currentConnectionId !== '') this.loadPubSubChannels()
        },
        activeChannel() {
            return this.customChannel !== '' ? this.customChannel : this.selectedChannel
        },
        sendToChannel() {
            if (this.selectedChannel === '' && this.customChannel === '') {
                this.$Message.error('请选择channel或输入自定义频道')
                return
            }
            if (this.channelMsg === '') return
            const channel = this.activeChannel()
            if (window.require) {
                Api.pubSub({ id: this.currentConnectionId, channel: channel, msg: this.channelMsg }, (data) => {
                    if (data.status === 200) {
                        this.channelMsg = ''
                        this.loadPubSubChannels()
                        this.$Message.destroy()
                        this.$Message.success('发送到channel:' + channel + '的消息成功')
                    } else {
                        this.$Message.error(data.msg)
                    }
                })
                return
            }
            const ws = window.$websocket
            if (!ws || ws.readyState !== 1) {
                // socket 处于 CLOSING/CLOSED 时 send 会抛异常, 先重连再提示用户重发
                this.$Message.error('消息通道已断开, 正在重连, 请稍后重试')
                this.schedulePubSubReconnect()
                return
            }
            ws.send(JSON.stringify(withApiToken({
                id: this.currentConnectionId,
                channel: channel,
                msg: this.channelMsg
            })))
        },
        openPubSubTab() {
            this.pubsubModal = !this.pubsubModal
            if (!this.pubsubModal) return
            // 发布订阅 / 服务监控 / 导入导出共用工作区, 同时只能显示一个
            this.infoModal = false
            this.transferVisible = false
            this.loadPubSubChannels()
        },
        openInfoTab() {
            // 服务监控是右侧默认面板, 不可关闭; 顶栏按钮只负责切回来
            this.infoModal = true
            this.pubsubModal = false
            this.transferVisible = false
        },
        showCliModal() {
            this.showJsonModal = true
        },
        loadPubSubChannels() {
            // 频道列表也走 websocket: 服务端回执里带回 channels, 由 onmessage 更新。
            // 必须先订阅, 否则服务端不会为这条 WS 建立订阅者。
            if (this.currentConnectionId === '') return
            this.ensurePubSubSubscribed()
            Api.pubSub({ id: this.currentConnectionId })
        },
        // 确保当前连接已在 websocket 侧建立订阅(PSubscribe *), 幂等
        ensurePubSubSubscribed() {
            if (this.isQtWebView() || this.currentConnectionId === '') return
            const ws = window.$websocket
            if (!ws) return
            if (ws.readyState !== 1) {
                // 连接还没就绪: 交给重连逻辑, 连上后会自动补订阅
                this.schedulePubSubReconnect()
                return
            }
            if (this.pubsubSubscribedId === this.currentConnectionId) return
            this.pubsubSubscribedId = this.currentConnectionId
            ws.send(JSON.stringify(withApiToken({ id: this.currentConnectionId })))
        },
        getPubSubTabKey() {
            return this.currentConnectionId + ''
        }
    }
}
