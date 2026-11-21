<template>
    <div ref="menu" class="rdm-dbmenu" :style="menuStyle" role="menu" tabindex="-1"
        @contextmenu.prevent.stop @mousedown.stop @keydown="onKeydown">
        <div class="rdm-dbmenu__head">
            <div class="rdm-dbmenu__row">
                <span class="rdm-dbmenu__db">DB{{ db.db }}</span>
                <span class="rdm-dbmenu__meta">{{ db.count }} keys</span>
            </div>
            <div class="rdm-dbmenu__conn" :title="connection">
                <span class="rdm-dbmenu__dot"></span>
                <span class="rdm-dbmenu__conn-name">{{ connection || '未命名连接' }}</span>
            </div>
        </div>
        <template v-for="(item, index) in items">
            <div v-if="item.divider" :key="'sep' + index" class="rdm-dbmenu__sep"></div>
            <button v-else :key="item.action" type="button" class="rdm-dbmenu__item"
                :class="{ 'is-danger': item.danger, 'is-disabled': item.disabled }"
                :disabled="item.disabled" role="menuitem" @click="$emit('select', item.action)">
                <span v-if="item.action === 'flush'" class="rdm-dbmenu__icon" v-html="broomSvg"></span>
                <Icon v-else :type="item.icon" />
                <span class="rdm-dbmenu__label">{{ item.label }}</span>
                <span v-if="item.disabled && readonly" class="rdm-dbmenu__hint">只读</span>
            </button>
        </template>
    </div>
</template>

<script>
// DB 节点的右键/更多菜单: 覆盖打开、刷新、增删导入导出等全部 DB 级操作
import { broomSvg } from '../utils/icons'

export default {
    name: 'DbContextMenu',
    props: {
        x: { type: Number, default: 0 },
        y: { type: Number, default: 0 },
        db: { type: Object, required: true },
        connection: { type: String, default: '' },
        readonly: { type: Boolean, default: false }
    },
    data() {
        return {
            left: this.x,
            top: this.y,
            ready: false,
            broomSvg
        }
    },
    computed: {
        menuStyle() {
            return {
                left: this.left + 'px',
                top: this.top + 'px',
                visibility: this.ready ? 'visible' : 'hidden'
            }
        },
        items() {
            const ro = this.readonly
            return [
                { action: 'open', label: '打开数据库', icon: 'md-folder-open' },
                { action: 'refresh', label: '刷新 Key 列表', icon: 'md-refresh' },
                { divider: true },
                { action: 'add', label: '添加 Key', icon: 'md-add', disabled: ro },
                { action: 'export', label: '导出此 DB', icon: 'md-download' },
                { action: 'import', label: '导入到此 DB', icon: 'md-cloud-upload', disabled: ro },
                { divider: true },
                { action: 'copy', label: '复制 DB 名', icon: 'md-copy' },
                { action: 'flush', label: '清空此 DB', icon: 'md-trash', danger: true, disabled: ro }
            ]
        }
    },
    watch: {
        x() { this.reposition() },
        y() { this.reposition() }
    },
    mounted() {
        this.reposition()
        document.addEventListener('mousedown', this.onDocumentMousedown, true)
        document.addEventListener('keydown', this.onDocumentKeydown, true)
        window.addEventListener('resize', this.close)
        window.addEventListener('scroll', this.close, true)
    },
    beforeDestroy() {
        document.removeEventListener('mousedown', this.onDocumentMousedown, true)
        document.removeEventListener('keydown', this.onDocumentKeydown, true)
        window.removeEventListener('resize', this.close)
        window.removeEventListener('scroll', this.close, true)
    },
    methods: {
        // 先量一次尺寸再定位, 保证贴边时菜单不会跑出视口
        reposition() {
            this.ready = false
            this.$nextTick(() => {
                const el = this.$refs.menu
                if (!el) return
                const margin = 8
                const rect = el.getBoundingClientRect()
                this.left = Math.max(margin, Math.min(this.x, window.innerWidth - rect.width - margin))
                this.top = Math.max(margin, Math.min(this.y, window.innerHeight - rect.height - margin))
                this.ready = true
                // 等 visibility 生效后再聚焦, hidden 元素无法获得焦点
                this.$nextTick(this.focusFirst)
            })
        },
        focusFirst() {
            const first = this.$refs.menu && this.$refs.menu.querySelector('.rdm-dbmenu__item:not(:disabled)')
            if (first) first.focus()
        },
        close() {
            this.$emit('close')
        },
        onDocumentMousedown(event) {
            if (this.$refs.menu && !this.$refs.menu.contains(event.target)) this.close()
        },
        onDocumentKeydown(event) {
            if (event.key !== 'Escape') return
            event.preventDefault()
            event.stopPropagation()
            this.close()
        },
        onKeydown(event) {
            if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
            event.preventDefault()
            const items = Array.prototype.slice.call(
                this.$refs.menu.querySelectorAll('.rdm-dbmenu__item:not(:disabled)')
            )
            if (items.length === 0) return
            const current = items.indexOf(document.activeElement)
            const next = event.key === 'ArrowDown'
                ? (current < 0 ? 0 : (current + 1) % items.length)
                : (current < 0 ? items.length - 1 : (current - 1 + items.length) % items.length)
            items[next].focus()
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './DbContextMenu.vue.style';
</style>
