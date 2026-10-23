// 复制到剪贴板: 优先用 navigator.clipboard, 非安全上下文(局域网 http)回退到 execCommand
export function copyText(text, Vue) {
    const notify = (ok) => {
        if (!Vue || !Vue.prototype.$Message) return
        const msg = ok ? '已复制到剪贴板' : '复制失败, 请手动选择文本'
        Vue.prototype.$Message[ok ? 'success' : 'error'](msg)
    }
    if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(text).then(() => notify(true)).catch((e) => notify(false, e))
        return
    }
    const textarea = window.document.createElement('textarea')
    textarea.value = text
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    window.document.body.appendChild(textarea)
    textarea.select()
    let ok = false
    try {
        ok = window.document.execCommand('copy')
    } catch (e) {
        ok = false
    }
    window.document.body.removeChild(textarea)
    notify(ok)
}
