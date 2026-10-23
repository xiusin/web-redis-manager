<template>
    <aside class="rdm-sidebar">
        <div class="rdm-panel-head">
            <span class="title"><Icon type="md-link" /> 连接</span>
            <span class="meta">{{ tree.length }}</span>
        </div>
        <div class="rdm-sidebar__scroll rdm-tree">
            <Tree :data="tree" :load-data="loadData" empty-text=""></Tree>
            <div class="rdm-sidebar__empty" v-if="tree.length === 0">
                <Icon type="md-git-network" />
                还没有任何连接<br />点击下方按钮添加一台 Redis
            </div>
        </div>
        <div class="rdm-sidebar__footer">
            <Button long icon="md-add" size="small" type="primary" @click="$emit('new-connection')">新建连接</Button>
        </div>
    </aside>
</template>

<script>
export default {
    name: 'AppSidebar',
    props: {
        tree: { type: Array, default: () => [] },
        // iView Tree 的异步加载入口, 由 MainPage 负责实现
        loadData: { type: Function, required: true }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './AppSidebar.vue.style';
</style>
