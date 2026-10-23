<template>
    <div class="rdm-empty">
        <div class="rdm-empty__inner">
            <div class="rdm-empty__head">
                <img class="rdm-empty__logo" draggable="false" src="static/redis.svg" />
                <div>
                    <div class="rdm-empty__title">还没有打开任何 key</div>
                    <div class="rdm-empty__sub">支持 String / Hash / List / Set / ZSet / Stream</div>
                </div>
            </div>

            <ol class="rdm-steps">
                <li>
                    <span class="no">1</span>
                    <div class="text">
                        <b>连接 Redis</b>
                        <span>展开左侧连接节点，选择要浏览的 DB</span>
                    </div>
                </li>
                <li>
                    <span class="no">2</span>
                    <div class="text">
                        <b>挑选 key</b>
                        <span>在 key 列表中点击，或按 <kbd>Ctrl</kbd> + <kbd>Space</kbd> 补全</span>
                    </div>
                </li>
                <li>
                    <span class="no">3</span>
                    <div class="text">
                        <b>编辑与监控</b>
                        <span>顶栏可打开服务监控、发布订阅与命令行</span>
                    </div>
                </li>
            </ol>
        </div>
    </div>
</template>

<script>
export default { name: 'EmptyState' }
</script>

<style lang="less">
@import '../../theme.less';
@import './EmptyState.vue.style';
</style>
