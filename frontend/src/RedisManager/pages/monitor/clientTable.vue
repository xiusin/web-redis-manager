<template>
    <div class="rdm-client">
        <div class="rdm-client__bar">
            <div class="stat">
                <span class="label">连接总数</span>
                <span class="value">{{ clients.length }}</span>
            </div>
            <div class="stat">
                <span class="label">空闲 &gt; 60s</span>
                <span class="value" :class="{ 'is-warning': idleCount > 0 }">{{ idleCount }}</span>
            </div>
            <div class="stat">
                <span class="label">阻塞</span>
                <span class="value">{{ blockedCount }}</span>
            </div>
            <span class="spacer"></span>
            <span class="hint">
                每 {{ interval / 1000 }} 秒刷新
                <template v-if="updatedAt"> · {{ updatedAt }}</template>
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
                { title: 'ID', key: 'id', width: 70, sortable: true, align: 'center', className: 'rdm-client-num' },
                { title: '地址', key: 'addr', width: 160, sortable: true, className: 'rdm-client-mono' },
                {
                    title: '名称',
                    key: 'name',
                    minWidth: 120,
                    sortable: true,
                    // 客户端名可能是 RDM:(3):CLIENT(1725) 这种长串, 折行会撑高整行
                    render: (h, { row }) => h('span', {
                        class: 'rdm-client-name',
                        attrs: { title: row.name || '' }
                    }, row.name || '')
                },
                { title: 'DB', key: 'db', width: 60, sortable: true, align: 'center', className: 'rdm-client-num' },
                { title: '命令', key: 'cmd', width: 100, className: 'rdm-client-mono' },
                { title: '存活(s)', key: 'age', width: 80, sortable: true, align: 'right', className: 'rdm-client-num' },
                { title: '空闲(s)', key: 'idle', width: 80, sortable: true, align: 'right', className: 'rdm-client-num' },
                {
                    title: '标记',
                    key: 'flags',
                    width: 80,
                    className: 'rdm-client-mono',
                    render: (h, { row }) => {
                        const flags = String(row.flags || '').trim()
                        if (!flags) return h('span', { class: 'rdm-client-flag is-empty' }, '—')
                        return h('span', { class: 'rdm-client-flag' }, flags)
                    }
                },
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
        blockedCount() {
            return this.clients.filter((item) => String(item.flags || '').indexOf('b') > -1).length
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
        gap: 0;
        padding: 8px 12px;
        margin-bottom: 8px;
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;
        box-shadow: @shadow-xs;

        .stat {
            display: flex;
            flex-direction: column;
            gap: 1px;
            min-width: 76px;

            & + .stat {
                margin-left: 16px;
                padding-left: 16px;
                border-left: 1px solid @ink-75;
            }

            .label {
                color: @ink-300;
                font-size: 10px;
                letter-spacing: 0.04em;
                text-transform: uppercase;
            }

            .value {
                color: @ink-900;
                font-family: @font-mono;
                font-size: 14px;
                font-weight: 600;
                line-height: 1.2;

                &.is-warning {
                    color: @warning;
                }
            }
        }

        .hint {
            color: @ink-300;
            font-size: 11px;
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

        .rdm-client-mono .ivu-table-cell {
            font-family: @font-mono;
            font-size: 11.5px;
        }

        .rdm-client-num .ivu-table-cell {
            font-variant-numeric: tabular-nums;
        }

        .rdm-client-name {
            display: block;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }

        .rdm-client-flag {
            display: inline-flex;
            align-items: center;
            height: 20px;
            padding: 0 6px;
            border-radius: 99px;
            background: @ink-50;
            color: @ink-500;
            font-family: @font-mono;
            font-size: 10px;
            line-height: 20px;

            &.is-empty {
                background: transparent;
                color: @ink-300;
            }
        }
    }

    &__pager {
        display: flex;
        justify-content: flex-end;
        padding-top: 8px;
    }
}
</style>
