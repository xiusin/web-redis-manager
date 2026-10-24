<template>
    <header class="rdm-topbar">
        <div class="rdm-topbar__brand">
            <img class="rdm-topbar__logo" draggable="false" src="static/redis.svg" alt="Redis Manager" />
            <span class="rdm-topbar__name">Redis Manager</span>
            <span class="rdm-topbar__ver">v2</span>
        </div>

        <div class="rdm-topbar__actions" v-if="!isDesktop">
            <button class="rdm-ghost-btn is-primary" @click="$emit('new-connection')">
                <Icon type="md-add" /> 新建连接
            </button>
            <template v-if="connectionId !== ''">
                <button class="rdm-ghost-btn is-divider" @click="$emit('info')">
                    <Icon type="md-pulse" /> 服务监控
                </button>
                <button class="rdm-ghost-btn" @click="$emit('pubsub')">
                    <Icon type="md-radio" /> 发布订阅
                </button>
                <button class="rdm-ghost-btn" @click="$emit('cli')">
                    <Icon type="md-terminal" /> 命令行
                </button>
                <button class="rdm-ghost-btn is-divider" @click="$emit('export')">
                    <Icon type="md-download" /> 导出
                </button>
                <button class="rdm-ghost-btn" @click="$emit('import')">
                    <Icon type="md-cloud-upload" /> 导入
                </button>
            </template>
        </div>

        <div class="rdm-topbar__spacer"></div>

        <div class="rdm-topbar__context" v-if="connectionId !== ''">
            <span class="ctx-dot"></span>
            <span class="ctx-name" :title="connection">{{ connection || '-' }}</span>
            <span class="ctx-sep" v-if="dbIndex > -1">|</span>
            <span class="ctx-db" v-if="dbIndex > -1">DB {{ dbIndex }}</span>
        </div>
    </header>
</template>

<script>
export default {
    name: 'AppTopbar',
    props: {
        isDesktop: { type: Boolean, default: false },
        connectionId: { type: [String, Number], default: '' },
        connection: { type: String, default: '' },
        dbIndex: { type: Number, default: -1 }
    }
}
</script>

<style lang="less">
@import '../../theme.less';

.rdm-topbar {
    position: relative;
    display: flex;
    align-items: center;
    gap: 4px;
    height: @topbar-height;
    flex: 0 0 @topbar-height;
    padding: 0 12px 0 14px;
    background: @chrome;
    color: #fff;
    z-index: 20;

    // 顶栏底部一条极细高光, 让深色面不显得糊
    &::after {
        content: '';
        position: absolute;
        left: 0;
        right: 0;
        bottom: 0;
        height: 1px;
        background: rgba(255, 255, 255, 0.06);
    }

    &__brand {
        display: flex;
        align-items: center;
        gap: 9px;
        margin-right: 14px;
        padding-right: 14px;
        border-right: 1px solid rgba(255, 255, 255, 0.09);
        user-select: none;
    }

    &__logo {
        width: 22px;
        height: 22px;
        filter: drop-shadow(0 1px 4px rgba(198, 48, 43, 0.45));
    }

    &__name {
        font-size: 13px;
        font-weight: 600;
        letter-spacing: 0.01em;
        color: #fff;
    }

    &__ver {
        padding: 0 5px;
        border-radius: @radius-xs;
        background: rgba(255, 255, 255, 0.1);
        color: rgba(255, 255, 255, 0.55);
        font-family: @font-mono;
        font-size: 9px;
        font-weight: 600;
        line-height: 15px;
        letter-spacing: 0.04em;
    }

    // 窄屏时顶栏按钮组先收缩, 不要被挤出可视区
    &__actions {
        display: flex;
        align-items: center;
        gap: 2px;
        min-width: 0;
        overflow: hidden;
    }

    &__spacer {
        flex: 1;
    }

    // 当前连接上下文: 不是胶囊, 而是一段带标签的定位文本
    &__context {
        display: flex;
        align-items: center;
        gap: 7px;
        min-width: 0;
        padding: 0 10px;
        height: 26px;
        border-radius: @radius-sm;
        background: rgba(255, 255, 255, 0.06);
        border: 1px solid rgba(255, 255, 255, 0.08);
        color: rgba(255, 255, 255, 0.9);
        font-size: 12px;

        .ctx-dot {
            width: 6px;
            height: 6px;
            flex: 0 0 6px;
            border-radius: 50%;
            background: @success;
            box-shadow: 0 0 0 3px fade(@success, 18%);
        }

        .ctx-name {
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
            max-width: 220px;
        }

        .ctx-sep {
            color: rgba(255, 255, 255, 0.2);
        }

        .ctx-db {
            font-family: @font-mono;
            font-size: 11px;
            color: rgba(255, 255, 255, 0.6);
        }
    }

    .rdm-ghost-btn {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        height: 28px;
        padding: 0 9px;
        border: none;
        border-radius: @radius-sm;
        background: transparent;
        color: rgba(255, 255, 255, 0.72);
        font-family: @font-sans;
        font-size: 12px;
        font-weight: 500;
        cursor: pointer;
        transition: background-color 0.14s ease, color 0.14s ease;

        .ivu-icon {
            font-size: 15px;
            color: rgba(255, 255, 255, 0.55);
            transition: color 0.14s ease;
        }

        &:hover {
            background: @chrome-hover;
            color: #fff;

            .ivu-icon {
                color: #fff;
            }
        }

        &:active {
            background: rgba(255, 255, 255, 0.14);
        }

        &.is-primary {
            background: @brand;
            color: #fff;

            .ivu-icon {
                color: #fff;
            }

            &:hover {
                background: @brand-hover;
            }
        }

        // 有内容时才出现的分隔
        &.is-divider {
            margin-left: 8px;

            &::before {
                content: '';
                width: 1px;
                height: 16px;
                margin-right: 10px;
                background: rgba(255, 255, 255, 0.1);
            }
        }

        white-space: nowrap;
    }

    // 极窄屏: 顶栏按钮只留图标, 保住连接上下文和主操作
    @media (max-width: 1240px) {
        &__actions {
            flex: 0 1 auto;
        }

        .rdm-ghost-btn.is-divider::before {
            margin-right: 6px;
        }
    }
}
</style>

