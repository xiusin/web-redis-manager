// 展示用的纯函数, 不依赖组件状态

export const PAGE_SIZE = 50 // 集合类型内容分页大小, 必须与后端 contentPageSize 一致

// 标签页用的短标题: 普通 key 保留头部与尾部, DB 标题保留括号里的数量
export function smllKey(str) {
    const text = String(str || '')
    const max = 26
    if (text.length <= max) return text
    const tail = text.indexOf('(') > -1 ? text.lastIndexOf('(') : text.length
    return text.substring(0, max - 6) + '…' + text.substring(Math.max(tail, max - 6))
}

// 表格列定义: 五种集合类型统一 序号 + 标识列 + 内容列
export function getColumns(type) {
    switch (type) {
        case 'hash':
            return [
                { type: 'index', width: 60, align: 'center' },
                { title: 'KEY', width: 160, key: 'key' },
                { title: 'VALUE', key: 'value' }
            ]
        case 'stream':
            return [
                { type: 'index', width: 60, align: 'center' },
                { title: 'ID', width: 160, key: 'key' },
                { title: 'CONTENT (field1 value1 [fieldN valueN]...)', key: 'value' }
            ]
        case 'zset':
            return [
                { type: 'index', width: 60, align: 'center' },
                {
                    title: 'VALUE',
                    width: 400,
                    key: 'value',
                    // 单元格只显示一行, 完整 member 放到 title 里; 单元格样式负责省略号
                    render: (h, { row }) => h('span', {
                        attrs: { title: row.fullValue && row.fullValue.value !== undefined ? row.fullValue.value : row.value }
                    }, row.value)
                },
                { title: 'SCORE', key: 'key', sortable: true, sortType: 'asc' }
            ]
        default:
            return [
                { type: 'index', width: 60, align: 'center' },
                { title: 'VALUE', key: 'value' }
            ]
    }
}

// 服务端已按页返回, 这里只做行数据整形 + 截断展示
export function formatRows(type, data) {
    if (!data) return []
    const strlen = 80
    const clip = (text) => (String(text).length > strlen ? String(text).substr(0, strlen) + '...' : text)
    const rows = []
    switch (type) {
        case 'hash':
            // 后端返回 [field, value, field, value, ...] 扁平数组
            for (let i = 0; i + 1 < data.length; i += 2) {
                rows.push({ key: data[i], value: clip(data[i + 1]), fullValue: data[i + 1] })
            }
            break
        case 'stream':
            data.forEach((item) => {
                Object.keys(item).forEach((id) => {
                    const fields = item[id] || []
                    rows.push({ key: id, value: fields.join(' '), fullValue: fields })
                })
            })
            break
        case 'zset':
            data.forEach((item) => {
                rows.push({ key: item.score, value: clip(item.value), fullValue: item })
            })
            break
        default:
            data.forEach((item) => {
                rows.push({ value: clip(item), fullValue: item })
            })
    }
    return rows
}

export function isEmptyObj(obj) {
    if (!obj) return true
    for (const k in obj) return false
    return true
}
