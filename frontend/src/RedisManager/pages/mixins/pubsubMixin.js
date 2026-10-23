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
                this.channelMsg = ''
                this.loadPubSubChannels()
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
            this.infoModal = false
            this.loadPubSubChannels()
        },
        openInfoTab() {
            this.infoModal = !this.infoModal
            if (this.infoModal) this.pubsubModal = false
        },
        showCliModal() {
            this.showJsonModal = true
        },
        loadPubSubChannels() {
            // 这条请求走的是普通 POST, 服务端不会把它当成订阅者。
            // 必须先在 websocket 上订阅, 否则频道里的消息永远到不了前端。
            this.ensurePubSubSubscribed()
            Api.pubSub({ id: this.currentConnectionId }, (data) => {
                if (data.status === 200) {
                    this.channels = data.data
                } else {
                    this.$Message.error(data.msg)
                }
            })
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
