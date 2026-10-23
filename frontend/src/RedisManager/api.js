import Vue from 'vue'

// wsSend 往已建立的 websocket 上发一条请求。
// 订阅链路的鉴权令牌必须在这里补: 后端在 WS 消息里要求同样的 api_token,
// 只在 HTTP 上带令牌会让"发布订阅"在开启令牌后静默失效。
const wsSend = (data) => {
    const payload = Object.assign({}, data || {})
    const token = Vue.prototype.$rdmApiToken
    if (token) payload.api_token = token
    if (window.$websocket && window.$websocket.readyState === 1) {
        window.$websocket.send(JSON.stringify(payload))
    }
}

export default {
    connectionTest: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/test', data, callback)
    },
    connectionSave: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/save', data, callback)
    },
    connectionList: (callback) => {
        return Vue.prototype.$Websocket.post('/redis/connection/list', null, callback)
    },
    removeConnection: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/remove', data, callback)
    },
    connectionServer: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/server', data, callback)
    },
    removeKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/removekey', data, callback)
    },
    removeRow: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/removerow', data, callback)
    },
    addKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/addkey', data, callback)
    },
    deleteKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/deleteKey', data, callback)
    },
    renameKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/renameKey', data, callback)
    },
    moveKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/moveKey', data, callback)
    },
    // 导出: key 为空时按 filter 导出整个 DB
    dumpKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/dumpKey', data, callback)
    },
    // 导出 Redis 原生 DUMP 载荷(base64), 用于无损耗迁移
    exportRDB: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/exportRDB', data, callback)
    },
    // 导入前预览: 只读探测目标库, 返回 create / overwrite / skip 明细
    importPreview: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/importPreview', data, callback)
    },
    importKeys: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/importKeys', data, callback)
    },
    importRDB: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/importRDB', data, callback)
    },

    flushDB: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/flushDB', data, callback)
    },
    updateKey: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/updatekey', data, callback)
    },
    sendCommand: (data, callback) => {
        return Vue.prototype.$Websocket.post('/redis/connection/command', data, callback)
    },
    getCommand: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/get-command', data, callback)
    },
    pubSub: (data, callback) => {
        // 订阅走长连接, 不能再发普通 POST: 服务端只把 WS 上的消息当订阅者
        if (callback) callback({ status: 200, msg: 'sent', data: null })
        return wsSend(data)
    },
    wsPost: wsSend,
    info: async (data, callback) => {
        return await Vue.prototype.$Websocket.post('/redis/connection/info', data, callback)
    },
    // 获取redis服务器信息
    serverInfo: async (data, callback) => {
        return await Vue.prototype.$http.get('/redis/command', data, callback)
    }
}
