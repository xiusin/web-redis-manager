<template>
    <footer class="rdm-statusbar">
        <span class="rdm-statusbar__item">
            <span class="dot"></span>
            {{ connectionId !== '' ? '已连接' : '待连接' }}
        </span>
        <span class="rdm-statusbar__item" v-if="connection !== ''">
            <Icon type="md-server" /> {{ connection }}
        </span>
        <span class="rdm-statusbar__item" v-if="dbIndex > -1">
            <Icon type="md-albums" /> <code>DB {{ dbIndex }}</code>
        </span>
        <span class="rdm-statusbar__spacer"></span>
        <span class="rdm-statusbar__item" v-if="keyCount">已加载 <code>{{ keyCount }}</code> keys</span>
        <span class="rdm-statusbar__item">Redis Manager</span>
    </footer>
</template>

<script>
export default {
    name: 'AppStatusbar',
    props: {
        connectionId: { type: [String, Number], default: '' },
        connection: { type: String, default: '' },
        dbIndex: { type: Number, default: -1 },
        keyCount: { type: Number, default: 0 }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './AppStatusbar.vue.style';
</style>
