// 请求传输层: 浏览器走 jquery, 桌面端走 astilectron 消息通道
import Vue from 'vue'
import $ from 'jquery'
import { apiToken, encryptData, pubsubSocketUrl } from './utils/session'

// 服务端可能开启了接口令牌(-api-token), 开启时所有 /redis 请求都要带上
function withToken(data) {
    const token = apiToken()
    if (!token) return data
    return Object.assign({}, data || {}, { api_token: token })
}

// 统一把回调结果收敛成对象: 桌面端可能回字符串, 也可能回已解析的对象
function settle(message, vm, callback) {
    vm.buttonLoading = false
    vm.$Message.destroy()
    let payload = message
    if (typeof message === 'string') {
        try {
            payload = JSON.parse(message)
        } catch (e) {
            payload = message
        }
    }
    return callback(payload)
}

// 浏览器端: 用 jquery 直接打 HTTP, 同时接管 websocket 的请求入口
export function initBrowserTransport(vm) {
    window.astilectron = {}
    window.$websocket = new WebSocket(pubsubSocketUrl())

    window.astilectron.fetch = (fn, url, data, callback) => {
        const withProgress = !url.endsWith('command') && !url.endsWith('info')
        if (withProgress) vm.$Progress.start()
        fn(url.startsWith('http') ? url : (process.env.NODE_ENV === 'production' ? window.location.origin : process.env.API_DOMAIN) + url,
            withToken(data),
            (message) => settle(message, vm, callback))
    }
    window.astilectron.post = (url, data, callback) => window.astilectron.fetch($.post, url, data, callback)
    window.astilectron.get = (url, data, callback) => window.astilectron.fetch($.getJSON, url, data, callback)
    Vue.prototype.$Websocket = window.astilectron
}

// 桌面端: 用 astilectron 消息通道, 请求参数整体加密
export function initDesktopTransport(vm) {
    window.document.addEventListener('astilectron-ready', () => {
        window.astilectron.sendMessage('/gek', (message) => {
            vm.sk = JSON.parse(message).data
            if (window.astilectron.post === undefined) {
                const send = (url, data, callback) => {
                    window.astilectron.sendMessage(url + encryptData(data, vm.sk), (payload) => settle(payload, vm, callback))
                }
                window.astilectron.post = send
                window.astilectron.get = send
            }
        })
        Vue.prototype.$Websocket = window.astilectron
    })
}

// 服务端提供了 GET 形式的 /redis/command, 保留给需要直连 http 的场景
export function initTransport(vm) {
    if (window.require) {
        initDesktopTransport(vm)
    } else {
        initBrowserTransport(vm)
    }
}
