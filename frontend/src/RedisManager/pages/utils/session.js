// 与 Vue 实例无关的运行时状态:
// 令牌/加密密钥/websocket 都挂在 window 上, 组件重建后仍然有效
import CryptoJS from 'crypto-js'

let cachedToken = null

// apiToken 来自构建期变量或 localStorage, 读一次就缓存
export function apiToken() {
    if (cachedToken !== null) return cachedToken
    let token = ''
    try {
        token = window.localStorage.getItem('rdm_api_token') || ''
    } catch (e) {
        token = ''
    }
    if (!token && typeof process !== 'undefined' && process.env) {
        token = process.env.API_TOKEN || ''
    }
    cachedToken = token
    return token
}

export function withApiToken(data) {
    const token = apiToken()
    if (!token) return data
    return Object.assign({}, data || {}, { api_token: token })
}

export function encryptData(data, sk) {
    return data ? '___::___' + CryptoJS.AES.encrypt(JSON.stringify(data), sk).toString() : ''
}

export function isQtWebView() {
    return !!window.isQtWebView
}

// 发布订阅用的 websocket 地址
export function pubsubSocketUrl() {
    const domain = process.env.NODE_ENV === 'production' ? window.location.origin : process.env.API_DOMAIN
    const token = apiToken()
    return domain.replace('http', 'ws') + '/redis/connection/pubsub' + (token ? '?api_token=' + encodeURIComponent(token) : '')
}
