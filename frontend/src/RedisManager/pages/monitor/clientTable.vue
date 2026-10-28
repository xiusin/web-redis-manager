<template>
    <div class="rdm-client">
        <div class="rdm-client__bar">
            <span class="hint">
                每 {{ interval / 1000 }} 秒刷新一次
                <template v-if="updatedAt"> · 最后更新 {{ updatedAt }}</template>
            </span>
            <span class="spacer"></span>
            <span class="summary">
                共 <b>{{ clients.length }}</b> 个连接 · 空闲 <b>{{ idleCount }}</b>
            </span>
            <Button size="small" :type="paused ? 'primary' : 'default'" :icon="paused ? 'md-play' : 'md-pause'"
                @click="$emit('toggle')">{{ paused ? '恢复刷新' : '暂停刷新' }}</Button>
        </div>
        <div class="rdm-client__table">
            <Table size="small" :columns="columns" :data="pageData" stripe :no-data-text="'暂无客户端连接'"></Table>
        </div>
        <div class="rdm-client__pager" v-if="clients.length > pageSize">
            <Page :total="clients.length" size="small" :current.sync="current" :page-size="pageSize" show-total />
        </div>
    </div>
</template>

<script>
export default {
    name: 'ClientTable',
    props: {
        clients: { type: Array, default: () => [] },
        interval: { type: Number, default: 2000 },
        paused: { type: Boolean, default: false },
        updatedAt: { type: String, default: '' },
        readOnly: { type: Boolean, default: false }
    },
    data() {
        return {
            current: 1,
            pageSize: 15,
            columns: [
                { title: 'ID', key: 'id', width: 70, sortable: true },
                { title: '地址', key: 'addr', width: 160, sortable: true },
                { title: '名称', key: 'name', minWidth: 120, sortable: true },
                { title: 'DB', key: 'db', width: 60, sortable: true },
                { title: '命令', key: 'cmd', width: 110 },
                { title: '存活(s)', key: 'age', width: 90, sortable: true },
                { title: '空闲(s)', key: 'idle', width: 90, sortable: true },
                { title: '标记', key: 'flags', width: 100 },
                {
                    title: '操作',
                    key: 'action',
                    width: 80,
                    align: 'center',
                    fixed: 'right',
                    render: (h, params) => {
                        // 本工具自身建立的连接不提供 Kill, 否则一按就把监控面板关掉
                        const isSelf = String(params.row.name || '').indexOf('RDM-') > -1
                        if (isSelf) return h('span', { style: { color: '#98a2b3' } }, '自身')
                        if (this.readOnly) return h('span', { style: { color: '#98a2b3' } }, '只读')
                        return h('Button', {
                            props: { type: 'error', size: 'small', ghost: true },
                            on: {
                                click: () => {
                                    this.$Modal.confirm({
                                        title: '关闭客户端连接',
                                        content: '确定要 Kill 掉 ' + params.row.addr + ' 吗？该连接会立即断开。',
                                        onOk: () => this.$emit('kill', params.row.addr)
                                    })
                                }
                            }
                        }, 'Kill')
                    }
                }
            ]
        }
    },
    computed: {
        idleCount() {
            // 空闲超过 60 秒算"占着不用", 这类连接一般是客户端泄漏
            return this.clients.filter((item) => Number(item.idle) > 60).length
        },
        pageData() {
            const start = (this.current - 1) * this.pageSize
            return this.clients.slice(start, start + this.pageSize)
        }
    },
    watch: {
        clients() {
            const maxPage = Math.max(1, Math.ceil(this.clients.length / this.pageSize))
            if (this.current > maxPage) this.current = maxPage
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';

.rdm-client {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;

    &__bar {
        display: flex;
        align-items: center;
        gap: 10px;
        padding: 0 2px 8px;

        .hint {
            color: @ink-300;
            font-size: 11px;
        }

        .summary {
            color: @ink-400;
            font-size: 11px;

            b {
                color: @ink-700;
                font-family: @font-mono;
                font-weight: 600;
            }
        }

        .spacer {
            flex: 1;
        }
    }

    &__table {
        flex: 1;
        min-height: 0;
        display: flex;
        flex-direction: column;
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;
        overflow: hidden;
    }

    &__pager {
        display: flex;
        justify-content: flex-end;
        padding-top: 8px;
    }
}
</style>
