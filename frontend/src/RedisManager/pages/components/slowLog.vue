<template>
    <Table class="rdm-slowlog" size="small" :columns="slowLogColumns" :data="slowLogs" stripe empty-text="暂无慢查询记录">
    </Table>
</template>

<script>

export default {
    name: 'SlowLog',
    props: {
        slowLogs: {
            type: Array,
            default: () => []
        }
    },
    data() {
        return {
            slowLogColumns: [
                {
                    title: '执行时间',
                    key: 'time',
                    width: 170
                },
                {
                    title: '耗时(μs)',
                    key: 'used_time',
                    width: 120,
                    sortable: true
                },
                {
                    title: '耗时(s)',
                    key: 'used_time_s',
                    width: 110,
                    sortable: true
                },
                {
                    title: '命令',
                    key: 'command',
                    ellipsis: true
                }
            ]
        }
    }
}
</script>

<style scoped>
/* 高度由 .rdm-info-panel 的 flex 布局撑满 */
.rdm-slowlog .ivu-table-wrapper {
    height: 100%;
}
</style>
