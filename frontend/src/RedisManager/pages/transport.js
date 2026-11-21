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

    // 并发请求计数: 第一个请求启动进度条, 最后一个结束才收掉,
    // 不能只靠 vue-progressbar 的自动动画, 否则短请求也会转十几秒
    let progressPending = 0
    const progressStart = () => {
        progressPending++
        if (progressPending === 1) vm.$Progress.start()
    }
    const progressStop = () => {
        progressPending = Math.max(0, progressPending - 1)
        if (progressPending === 0) vm.$Progress.finish()
    }

    window.astilectron.fetch = (fn, url, data, callback) => {
        const withProgress = !url.endsWith('command') && !url.endsWith('info')
        if (withProgress) progressStart()
        const done = (message) => {
            if (withProgress) progressStop()
            settle(message, vm, callback)
        }
        const request = fn(url.startsWith('http') ? url : (process.env.NODE_ENV === 'production' ? window.location.origin : process.env.API_DOMAIN) + url,
            withToken(data),
            done)
        // 网络层失败(服务未启动/断网)不会走成功回调, 这里兜底收掉进度条
        if (withProgress && request && typeof request.fail === 'function') {
            request.fail(() => {
                progressStop()
                settle({ status: 0, msg: '请求失败, 请检查服务是否可用' }, vm, callback)
            })
        }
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
