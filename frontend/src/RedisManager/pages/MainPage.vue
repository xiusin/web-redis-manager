<style lang="less" rel="stylesheet/less">
    @import '../theme.less';

    // =====================================================
    // 骨架: 顶栏 / 两栏面板 / 工作台 / 状态栏
    // 空间感靠三层面的明度差 + 1px 描边建立, 不靠阴影
    // =====================================================
    .rdm {
        display: flex;
        flex-direction: column;
        height: 100%;
        background: @app-bg;
        color: @ink-700;
        font-size: 13px;
    }

    // ---------------- 顶栏 ----------------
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

        &__actions {
            display: flex;
            align-items: center;
            gap: 2px;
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
                color: rgba(255, 255, 255, 0.62);
                font-family: @font-mono;
                font-size: 11px;
                letter-spacing: 0.02em;
            }
        }
    }

    // 顶栏按钮: 无边框幽灵态, 靠 hover 底色区分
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
    }

    // ---------------- 主体三栏 ----------------
    .rdm-body {
        display: flex;
        flex: 1;
        min-height: 0;
    }

    // 面板头: 统一节奏, 标题弱化, 语境信息靠右
    .rdm-panel-head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        height: @panel-head-height;
        flex: 0 0 @panel-head-height;
        padding: 0 12px;
        background: @surface-sunken;
        border-bottom: 1px solid @line;
        user-select: none;

        .title {
            display: flex;
            align-items: center;
            gap: 6px;
            color: @ink-400;
            font-size: 11px;
            font-weight: 700;
            letter-spacing: 0.07em;
            text-transform: uppercase;

            .ivu-icon {
                color: @ink-300;
                font-size: 13px;
            }
        }

        .meta {
            color: @ink-300;
            font-family: @font-mono;
            font-size: 11px;
            letter-spacing: 0.01em;
            font-variant-numeric: tabular-nums;
        }
    }

    // 侧边连接树
    .rdm-sidebar {
        display: flex;
        flex-direction: column;
        flex: 0 0 @sidebar-width;
        width: @sidebar-width;
        min-width: 0;
        background: @surface;
        border-right: 1px solid @line;

        &__scroll {
            flex: 1;
            min-height: 0;
            overflow-y: auto;
            overflow-x: hidden;
            padding: 6px 6px 12px;
        }

        &__empty {
            padding: 44px 16px;
            text-align: center;
            color: @ink-300;
            font-size: 12px;
            line-height: 1.75;

            .ivu-icon {
                display: block;
                margin-bottom: 10px;
                font-size: 20px;
                color: @ink-200;
            }
        }

        &__footer {
            padding: 8px 10px;
            border-top: 1px solid @line;
            background: @surface-sunken;
        }
    }

    .rdm-tree {
        .ivu-tree {
            font-size: 13px;
        }

        .ivu-tree ul {
            font-size: 13px;
        }

        // 每个 li 自己就是一行: 箭头与标题在同一基线上
        .ivu-tree li {
            margin: 0;
        }

        .ivu-tree > ul > li,
        .ivu-tree ul > li {
            display: flex;
            align-items: center;
            flex-wrap: wrap;
            min-height: @row-height;
        }

        // 树节点: 定高圆角块, 选中靠左侧色条而非整行填充
        .ivu-tree-title {
            position: relative;
            display: flex;
            align-items: center;
            flex: 1;
            min-width: 0;
            height: @row-height;
            padding: 0 6px;
            border-radius: @radius-sm;
            color: @ink-600;
            font-size: 12.5px;
            line-height: @row-height;
            transition: background-color 0.12s ease, color 0.12s ease;

            &:hover {
                background: @ink-50;
                color: @ink-900;

                .node-actions {
                    opacity: 1;
                }
            }

            &-selected,
            &-selected:hover {
                background: @brand-soft;
                color: @brand-active;
                font-weight: 600;
            }
        }

        // 树里的箭头收敛一点
        .ivu-tree-arrow {
            flex: 0 0 18px;
            width: 18px;
            height: @row-height;
            line-height: @row-height;
            text-align: center;
            font-size: 12px;
            color: @ink-300;
            transition: transform 0.16s ease;

            &:hover {
                color: @ink-500;
            }
        }

        // 子级缩进: 用左侧细导轨表达层级, 比纯缩进更清楚
        .ivu-tree-children {
            flex: 0 0 100%;
            padding-left: 10px;
            margin-left: 8px;
            border-left: 1px solid @line;
        }

        // 树节点内的操作按钮: 默认隐藏, hover 才出现
        .node-actions {
            display: inline-flex;
            align-items: center;
            gap: 0;
            float: right;
            opacity: 0;
            transition: opacity 0.12s ease;

            .ivu-btn {
                width: 20px;
                height: 20px;
                padding: 0;
                border: none;
                background: transparent;
                color: @ink-400;
                box-shadow: none;
                font-size: 12px;

                &:hover {
                    background: @ink-100;
                    color: @ink-700;
                }

                &.danger:hover {
                    background: fade(@danger, 12%);
                    color: @danger;
                }
            }
        }

        .ivu-tree-title-selected .node-actions {
            opacity: 1;
        }

        .node-row {
            display: flex;
            align-items: center;
            justify-content: space-between;
            flex: 1;
            min-width: 0;
            height: 100%;
        }

        .node-label {
            display: flex;
            align-items: center;
            gap: 6px;
            min-width: 0;
            max-width: calc(100% - 46px);

            .ivu-icon {
                flex: 0 0 auto;
                color: @ink-300;
                font-size: 13px;
            }

            span {
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
            }
        }
    }

    // key 列表面板
    .rdm-keylist {
        display: flex;
        flex-direction: column;
        flex: 0 0 @keylist-width;
        width: @keylist-width;
        min-width: 0;
        background: @surface;
        border-right: 1px solid @line;

        &__search {
            position: relative;
            flex: 0 0 auto;
            padding: 8px 10px;
            border-bottom: 1px solid @line;
            background: @surface;

            .ivu-input-wrapper {
                display: block;
            }

            .ivu-input {
                height: 30px;
                padding-left: 32px;
                background: @ink-50;
                border-color: transparent;
                border-radius: @radius-sm;
                font-family: @font-mono;
                font-size: 12px;
                color: @ink-700;
                transition: background-color 0.14s ease, border-color 0.14s ease, box-shadow 0.14s ease;

                &::placeholder {
                    color: @ink-300;
                }

                &:hover {
                    background: @ink-75;
                }

                &:focus {
                    background: @surface;
                    border-color: fade(@brand, 50%);
                    box-shadow: 0 0 0 3px @brand-soft;
                }
            }

            // 放大镜固定在输入框左侧, 不占 clearable 的点击区
            .search-icon {
                position: absolute;
                left: 22px;
                top: 17px;
                z-index: 3;
                color: @ink-300;
                font-size: 13px;
                pointer-events: none;
            }
        }

        // 列表与"加载更多"上下分区, 列表独占剩余高度
        &__body {
            display: flex;
            flex: 1;
            min-height: 0;
            flex-direction: column;
            background: @surface-sunken;

            > .virt-list {
                flex: 1;
                min-height: 0;
            }
        }

        &__more {
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 5px;
            flex: 0 0 32px;
            height: 32px;
            border-top: 1px solid @line;
            background: @surface;
            color: @brand;
            font-size: 12px;
            font-weight: 500;
            cursor: pointer;
            transition: background-color 0.14s ease;

            .ivu-icon {
                font-size: 13px;
            }

            &:hover {
                background: @brand-soft;
            }
        }
    }

    // 工作区
    .rdm-workspace {
        position: relative;
        display: flex;
        flex-direction: column;
        flex: 1;
        min-width: 0;
        min-height: 0;
        background: @surface;
    }

    .rdm-toolbar {
        display: flex;
        align-items: center;
        gap: 10px;
        height: @quickbar-height;
        flex: 0 0 @quickbar-height;
        padding: 0 14px;
        border-bottom: 1px solid @line;
        background: @surface;

        &__key {
            display: flex;
            align-items: center;
            gap: 8px;
            min-width: 0;
            flex: 0 1 auto;

            .key-text {
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
                font-family: @font-mono;
                font-size: 12px;
                color: @ink-700;
            }
        }

        &__spacer {
            flex: 1 1 auto;
            min-width: 12px;
        }

        // 操作区: 默认弱化, hover 才显形, 避免整条工具条全是按钮
        &__ops {
            display: flex;
            align-items: center;
            gap: 2px;
            flex: 0 0 auto;

            .ivu-btn {
                height: 26px;
                padding: 0 8px;
                border: none;
                background: transparent;
                box-shadow: none;
                color: @ink-500;
                font-size: 12px;
                font-weight: 500;
                transition: background-color 0.14s ease, color 0.14s ease;

                .ivu-icon {
                    font-size: 13px;
                    color: @ink-400;
                    transition: color 0.14s ease;
                }

                &:hover {
                    background: @ink-75;
                    color: @ink-800;

                    .ivu-icon {
                        color: @ink-600;
                    }
                }

                &.is-danger:hover {
                    background: fade(@danger, 9%);
                    color: @danger;

                    .ivu-icon {
                        color: @danger;
                    }
                }
            }

            .op-sep {
                width: 1px;
                height: 14px;
                margin: 0 4px;
                background: @line;
            }
        }
    }

    .rdm-tag {
        display: inline-flex;
        align-items: center;
        height: 20px;
        padding: 0 7px;
        border-radius: @radius-sm;
        font-family: @font-mono;
        font-size: 10px;
        font-weight: 700;
        letter-spacing: 0.06em;
        text-transform: uppercase;
        flex: 0 0 auto;

        &--string { background: fade(@info, 12%); color: darken(@info, 8%); }
        &--hash { background: fade(@brand, 12%); color: @brand; }
        &--list { background: fade(@warning, 14%); color: darken(@warning, 12%); }
        &--set { background: fade(@success, 14%); color: darken(@success, 8%); }
        &--zset { background: fade(@danger, 12%); color: @danger; }
        &--stream { background: fade(#7a5af8, 12%); color: #6941c6; }
        &--default { background: @ink-50; color: @ink-400; }
    }

    // 度量块: TTL / SIZE, 用一条细竖线与 key 名分隔
    .rdm-chip {
        position: relative;
        display: inline-flex;
        align-items: baseline;
        gap: 5px;
        padding-left: 13px;
        color: @ink-600;
        font-family: @font-mono;
        font-size: 11.5px;
        font-variant-numeric: tabular-nums;
        flex: 0 0 auto;

        &::before {
            content: '';
            position: absolute;
            left: 0;
            top: 50%;
            width: 1px;
            height: 11px;
            transform: translateY(-50%);
            background: @line-strong;
        }

        .label {
            color: @ink-300;
            font-family: @font-sans;
            font-size: 10px;
            font-weight: 600;
            letter-spacing: 0.05em;
            text-transform: uppercase;
        }
    }

    .rdm-tabs {
        display: flex;
        flex: 1;
        min-height: 0;

        .ivu-tabs {
            display: flex;
            flex-direction: column;
            flex: 1;
            min-height: 0;
        }

        // 标签条: 轻量下划线, 不做成卡片, 避免与工具条抢重量
        .ivu-tabs-bar {
            margin-bottom: 0;
            padding: 0 10px;
            background: @surface-sunken;
            border-bottom: 1px solid @line;
        }

        .ivu-tabs-nav-container {
            height: 36px;
        }

        .ivu-tabs-nav-wrap {
            margin-bottom: 0;
        }

        .ivu-tabs-tab {
            position: relative;
            height: 36px;
            margin: 0 2px 0 0;
            padding: 0 10px;
            border: none;
            border-radius: 0;
            background: transparent;
            color: @ink-400;
            font-family: @font-mono;
            font-size: 12px;
            transition: color 0.14s ease;

            &:hover {
                color: @ink-700;
            }
        }

        .ivu-tabs-tab-active,
        .ivu-tabs-tab-active:hover {
            color: @ink-900;
            font-weight: 600;
        }

        .ivu-tabs-tab-active::after {
            content: '';
            position: absolute;
            left: 10px;
            right: 10px;
            bottom: 0;
            height: 2px;
            border-radius: 2px 2px 0 0;
            background: @brand;
        }

        .ivu-tabs-tab .ivu-icon-ios-close {
            margin-left: 5px;
            width: 15px;
            height: 15px;
            border-radius: @radius-xs;
            color: @ink-300;
            font-size: 15px;
            line-height: 15px;
            transition: background-color 0.14s ease, color 0.14s ease;

            &:hover {
                background: @ink-100;
                color: @ink-700;
            }
        }

        .ivu-tabs-ink-bar {
            display: none;
        }

        .ivu-tabs-content {
            flex: 1;
            min-height: 0;
        }

        .ivu-tabs-tabpane {
            height: 100%;
            min-height: 0;
            display: flex;
            flex-direction: column;
        }
    }

    // key 详情: string 编辑区
    .rdm-editor {
        display: flex;
        flex-direction: column;
        flex: 1;
        min-height: 0;
        padding: 12px;

        &__head {
            display: flex;
            align-items: center;
            gap: 8px;
            height: 28px;
            flex: 0 0 28px;
            padding: 0 2px;
            margin-bottom: 8px;

            .label {
                color: @ink-500;
                font-size: 12px;
                font-weight: 600;
            }

            .hint {
                color: @ink-300;
                font-size: 11px;
                font-variant-numeric: tabular-nums;
            }

            .spacer {
                flex: 1;
            }
        }

        &__body {
            flex: 1;
            min-height: 120px;
            display: flex;
            flex-direction: column;
            overflow: hidden;
            border: 1px solid @line;
            border-radius: @radius;
            background: @surface;
            transition: border-color 0.14s ease, box-shadow 0.14s ease;

            &:focus-within {
                border-color: fade(@brand, 45%);
                box-shadow: 0 0 0 3px @brand-soft;
            }

            .vue-codemirror {
                flex: 1;
                min-height: 0;
            }

            .CodeMirror {
                height: 100%;
                font-family: @font-mono;
                font-size: 12.5px;
                line-height: 1.75;
                color: @ink-700;
                background: transparent;
            }
        }

        // 底部操作条: 与编辑区同宽的独立条, 视觉上收住整个面板
        &__foot {
            display: flex;
            align-items: center;
            justify-content: flex-end;
            gap: 8px;
            flex: 0 0 44px;
            height: 44px;
            margin-top: 10px;
            padding: 0 2px;
            border-top: 1px solid @line;

            .hint {
                margin-right: auto;
                color: @ink-300;
                font-size: 11px;
            }
        }
    }

    .rdm-split {
        display: flex;
        flex: 1;
        min-height: 0;
        gap: 12px;
        padding: 12px;

        &__main {
            flex: 1;
            min-width: 0;
            min-height: 0;
            display: flex;
            flex-direction: column;
            overflow: hidden;
        }

        &__side {
            flex: 0 0 236px;
            width: 236px;
            display: flex;
            flex-direction: column;
            gap: 10px;
            overflow-y: auto;
        }
    }

    .rdm-sideblock {
        padding: 12px;
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;

        &__title {
            display: flex;
            align-items: center;
            justify-content: space-between;
            margin-bottom: 10px;
            color: @ink-500;
            font-size: 12px;
            font-weight: 600;

            .ivu-icon {
                color: @ink-300;
                font-size: 13px;
            }
        }

        .stack > * + * {
            margin-top: 8px;
        }

        .page-hint {
            display: block;
            text-align: center;
            color: @ink-300;
            font-family: @font-mono;
            font-size: 11px;
            letter-spacing: 0.02em;
        }

        // 侧栏提示不做成大色块, 收成一行带左线的说明
        .ivu-alert {
            padding: 7px 10px;
            border: none;
            border-left: 2px solid @warning;
            border-radius: @radius-xs;
            background: fade(@warning, 7%);
            color: @ink-600;
            font-size: 11.5px;
            line-height: 1.6;
        }

        .ivu-alert-icon {
            display: none;
        }

        .ivu-alert-desc {
            margin-left: 0;
        }
    }

    .rdm-tablewrap {
        position: relative;
        display: flex;
        flex-direction: column;
        flex: 1 1 0;
        min-height: 120px;
        border: 1px solid @line;
        border-radius: @radius;
        overflow: hidden;
        background: @surface;

        // 选中行底色跟着数据走(row-class-name), 不依赖 iView 的行号高亮:
        // 翻页/检索后行号会重排, 行号高亮会指到另一条数据上
        .ivu-table-row.rdm-row--active td {
            background: @brand-soft;
        }

        // 表格走紧凑密度: 32px 行高, 表头加粗但不喊
        .ivu-table {
            font-size: 12.5px;

            th {
                height: 34px;
                padding: 0;
                background: @surface-sunken;
                color: @ink-400;
                font-size: 11px;
                font-weight: 600;
                letter-spacing: 0.02em;
                text-transform: none;
                border-bottom: 1px solid @line;
            }

            td {
                height: 32px;
                padding: 0;
                border-bottom: 1px solid @ink-75;
                color: @ink-600;
            }

            &-row:last-child td {
                border-bottom: none;
            }

            &-row:hover td {
                background: @ink-50 !important;
            }

            // 选中行: 左侧色条 + 浅底, 不用整行品牌色
            &-row-highlight td {
                background: @brand-soft !important;
            }

            &-cell {
                padding: 0 12px;
                line-height: 32px;
            }
        }

        .ivu-table-tip {
            td {
                height: auto;
                padding: 28px 0;
                border-bottom: none;
                color: @ink-300;
                font-size: 12px;
            }
        }

        // 不传 height 时 iView 按内容撑开, 这里让表格填满容器并内部滚动
        .ivu-table-wrapper {
            flex: 1;
            min-height: 0;
            border: none;
            display: flex;
            flex-direction: column;
        }

        .ivu-table {
            flex: 1;
            min-height: 0;
            display: flex;
            flex-direction: column;
        }

        .ivu-table-body {
            flex: 1;
            min-height: 0;
            overflow: auto;
        }
    }

    // 选中行的内容编辑区: 弹性高度, 保底 140px, 不与表格抢空间
    .rdm-roweditor {
        flex: 0 0 168px;
        height: 168px;
        display: flex;
        flex-direction: column;
        margin-top: 10px;
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;
        overflow: hidden;

        &__hint {
            display: flex;
            flex: 1;
            align-items: center;
            justify-content: center;
            padding: 0 16px;
            color: @ink-300;
            font-size: 12px;
            user-select: none;
        }

        .vue-codemirror {
            flex: 1;
            min-height: 0;
            overflow: hidden;
        }

        .CodeMirror {
            height: 100%;
            font-family: @font-mono;
            font-size: 12px;
            color: @ink-700;
        }

        &__head {
            display: flex;
            align-items: center;
            gap: 10px;
            height: 34px;
            flex: 0 0 34px;
            padding: 0 10px;
            border-bottom: 1px solid @line;
            background: @surface-sunken;

            .title {
                color: @ink-500;
                font-size: 12px;
                font-weight: 600;
            }

            .row-key {
                max-width: 260px;
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
                color: @ink-500;
                font-family: @font-mono;
                font-size: 11px;
            }

            .spacer {
                flex: 1;
            }
        }

        .vue-codemirror {
            flex: 1;
            min-height: 0;
            overflow: hidden;
        }

        .CodeMirror {
            height: 100%;
            font-family: @font-mono;
            font-size: 12px;
            color: @ink-700;
        }
    }

    // 空状态
    // 工作台起始页: 用操作步骤代替营销式空态
    .rdm-empty {
        display: flex;
        flex: 1;
        user-select: none;
        align-items: center;
        justify-content: center;
        padding: 40px 24px;
        overflow-y: auto;

        &__inner {
            width: 100%;
            max-width: 460px;
        }

        &__head {
            display: flex;
            align-items: center;
            gap: 14px;
            margin-bottom: 26px;
        }

        &__logo {
            width: 42px;
            height: 42px;
            flex: 0 0 42px;
            opacity: 0.95;
        }

        &__title {
            color: @ink-900;
            font-size: 15px;
            font-weight: 600;
            letter-spacing: -0.01em;
            line-height: 1.5;
        }

        &__sub {
            margin-top: 2px;
            color: @ink-300;
            font-family: @font-mono;
            font-size: 11px;
        }
    }

    // 步骤列表: 序号 + 标题 + 说明, 左侧一条竖线串起来
    .rdm-steps {
        margin: 0;
        padding: 0;
        list-style: none;
        position: relative;

        &::before {
            content: '';
            position: absolute;
            left: 11px;
            top: 12px;
            bottom: 12px;
            width: 1px;
            background: @line;
        }

        li {
            position: relative;
            display: flex;
            gap: 14px;
            padding: 9px 0;

            .no {
                position: relative;
                z-index: 1;
                display: flex;
                align-items: center;
                justify-content: center;
                width: 23px;
                height: 23px;
                flex: 0 0 23px;
                border: 1px solid @line-strong;
                border-radius: 50%;
                background: @surface;
                color: @ink-400;
                font-family: @font-mono;
                font-size: 11px;
                font-weight: 600;
            }

            .text {
                display: flex;
                flex-direction: column;
                gap: 2px;
                min-width: 0;
                padding-top: 1px;

                b {
                    color: @ink-700;
                    font-size: 12.5px;
                    font-weight: 600;
                }

                span {
                    color: @ink-400;
                    font-size: 12px;
                    line-height: 1.6;
                }
            }

            kbd {
                padding: 0 4px;
                border: 1px solid @line-strong;
                border-bottom-width: 2px;
                border-radius: @radius-xs;
                background: @ink-50;
                font-family: @font-mono;
                font-size: 10px;
                color: @ink-500;
            }
        }
    }

    // 浮层面板 (PubSub / Info)
    .rdm-overlay {
        position: absolute;
        inset: 0;
        z-index: 10;
        display: flex;
        flex-direction: column;
        background: @app-bg;

        &__head {
            display: flex;
            align-items: center;
            gap: 10px;
            height: @quickbar-height;
            flex: 0 0 @quickbar-height;
            padding: 0 12px;
            background: @surface;
            border-bottom: 1px solid @ink-100;

            .title {
                display: flex;
                align-items: center;
                gap: 6px;
                color: @ink-900;
                font-size: 13px;
                font-weight: 600;

                .ivu-icon {
                    color: @brand;
                }
            }

            .desc {
                color: @ink-300;
                font-size: 12px;
            }

            .spacer {
                flex: 1;
            }
        }

        &__body {
            flex: 1;
            min-height: 0;
            overflow: auto;
            padding: 12px;
        }
    }

    .rdm-pubsub {
        display: flex;
        flex-direction: column;
        flex: 1;
        min-height: 0;
        background: @surface;

        &__bar {
            display: flex;
            align-items: flex-end;
            gap: 10px;
            padding: 12px;
            border-bottom: 1px solid @line;
            background: @surface-sunken;

            .field {
                display: flex;
                flex-direction: column;
                gap: 5px;
                flex: 0 0 180px;
                min-width: 0;

                &--channel {
                    flex: 0 0 190px;
                }

                &--msg {
                    flex: 1 1 auto;
                }

                &__label {
                    color: @ink-400;
                    font-size: 11px;
                    font-weight: 600;
                    letter-spacing: 0.02em;
                }
            }

            .ivu-btn {
                margin-bottom: 1px;
            }
        }

        &__log {
            flex: 1;
            min-height: 0;
            margin: 0;
            padding: 12px;
            overflow: auto;
            list-style: none;
            background: @surface-sunken;

            li {
                margin-bottom: 6px;
                padding: 7px 10px;
                border: 1px solid @line;
                border-left: 2px solid @brand;
                border-radius: @radius-xs;
                background: @surface;
                color: @ink-600;
                font-family: @font-mono;
                font-size: 12px;
                line-height: 1.6;
                user-select: text;
                word-break: break-all;
            }
        }
    }

    .rdm-loading {
        position: absolute;
        inset: 0;
        z-index: 20;
        display: flex;
        align-items: center;
        justify-content: center;
        background: rgba(255, 255, 255, 0.72);
        backdrop-filter: blur(1px);

        &__box {
            display: flex;
            align-items: center;
            gap: 10px;
            padding: 10px 16px;
            border-radius: @radius;
            background: @surface;
            box-shadow: @shadow-md;
            color: @ink-600;
            font-size: 12px;

            .key {
                max-width: 260px;
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
                color: @ink-900;
                font-family: @font-mono;
            }
        }
    }

    .rdm-spinner {
        width: 14px;
        height: 14px;
        border: 2px solid @ink-100;
        border-top-color: @brand;
        border-radius: 50%;
        animation: rdm-spin 0.7s linear infinite;
    }

    @keyframes rdm-spin {
        to {
            transform: rotate(360deg);
        }
    }

    .rdm-statusbar {
        display: flex;
        align-items: center;
        gap: 14px;
        height: @statusbar-height;
        flex: 0 0 @statusbar-height;
        padding: 0 14px;
        border-top: 1px solid @ink-100;
        background: @surface;
        color: @ink-400;
        font-size: 11px;

        &__item {
            display: flex;
            align-items: center;
            gap: 5px;

            .dot {
                width: 6px;
                height: 6px;
                border-radius: 50%;
                background: @success;
            }

            code {
                font-family: @font-mono;
                color: @ink-500;
            }
        }

        &__spacer {
            flex: 1;
        }
    }

    .rdm-modal-form {
        .ivu-form-item {
            margin-bottom: 16px;
        }
    }
</style>
<template>
    <div class="rdm">
        <!-- ============ 顶栏 ============ -->
        <header class="rdm-topbar">
            <div class="rdm-topbar__brand">
                <img class="rdm-topbar__logo" draggable="false" src="static/redis.svg" alt="Redis Manager" />
                <span class="rdm-topbar__name">Redis Manager</span>
                <span class="rdm-topbar__ver">v2</span>
            </div>

            <div class="rdm-topbar__actions" v-if="!isQtWebView()">
                <button class="rdm-ghost-btn is-primary" @click="showLoginModal()">
                    <Icon type="md-add" /> 新建连接
                </button>
                <template v-if="currentConnectionId !== ''">
                    <button class="rdm-ghost-btn is-divider" @click="openInfoTab()">
                        <Icon type="md-pulse" /> 服务监控
                    </button>
                    <button class="rdm-ghost-btn" @click="openPubSubTab()">
                        <Icon type="md-radio" /> 发布订阅
                    </button>
                    <button class="rdm-ghost-btn" @click="showCliModal">
                        <Icon type="md-terminal" /> 命令行
                    </button>
                </template>
            </div>

            <div class="rdm-topbar__spacer"></div>

            <div class="rdm-topbar__context" v-if="currentConnectionId !== ''">
                <span class="ctx-dot"></span>
                <span class="ctx-name" :title="currentConnection">{{ currentConnection || '-' }}</span>
                <span class="ctx-sep" v-if="currentDbIndex > -1">|</span>
                <span class="ctx-db" v-if="currentDbIndex > -1">DB {{ currentDbIndex }}</span>
            </div>
        </header>

        <!-- ============ 主体 ============ -->
        <div class="rdm-body">
            <!-- 连接树 -->
            <aside class="rdm-sidebar" v-if="!isQtWebView()">
                <div class="rdm-panel-head">
                    <span class="title"><Icon type="md-link" /> 连接</span>
                    <span class="meta">{{ connectionTreeList.length }}</span>
                </div>
                <div class="rdm-sidebar__scroll rdm-tree">
                    <Tree :data="connectionTreeList" :load-data="loadData" empty-text="">
                    </Tree>
                    <div class="rdm-sidebar__empty" v-if="connectionTreeList.length === 0">
                        <Icon type="md-git-network" />
                        还没有任何连接<br />点击下方按钮添加一台 Redis
                    </div>
                </div>
                <div class="rdm-sidebar__footer">
                    <Button long icon="md-add" size="small" type="primary" @click="showLoginModal()">新建连接</Button>
                </div>
            </aside>

            <!-- key 列表 -->
            <section class="rdm-keylist">
                <div class="rdm-panel-head">
                    <span class="title"><Icon type="md-key" /> Keys</span>
                    <span class="meta">
                        <template v-if="keyFilter.trim()">匹配 {{ currentTotalKeyNum }} · </template>
                        {{ filteredKeys.length }}<template v-if="currentTotalKeyNum > keysList.length"> / {{ currentTotalKeyNum }}</template>
                    </span>
                </div>
                <div class="rdm-keylist__search">
                    <Icon class="search-icon" type="ios-search" />
                    <Input :placeholder="keyFilterPlaceholder" clearable v-model="keyFilter" @on-enter="reloadKeys"
                        @on-change="onKeyFilterChange" />
                    <Tooltip v-if="keyFilter" content="在服务端按 MATCH 过滤整个 DB, 不是只筛当前已加载的 key" placement="bottom-end">
                        <Icon class="search-icon" type="ios-information-circle-outline" />
                    </Tooltip>
                </div>
                <div class="rdm-keylist__body">
                    <VirtualList v-if="currentConnectionId !== '' && currentDbIndex > -1" :items="filteredKeys"
                        :active-index="activeKeyIndex" removable height="100%" @on-select="selectKey"
                        @on-remove="removeKey" />
                    <div class="rdm-sidebar__empty" v-else>
                        <Icon type="md-key" />
                        左侧展开连接并选择 DB<br />这里会列出该库下的 key
                    </div>
                    <div v-if="keyCursor !== '0'" class="rdm-keylist__more" @click="loadMoreKeys">
                        <Icon type="ios-arrow-down" /> 加载更多（{{ keysList.length }}/{{ currentTotalKeyNum }}）
                    </div>
                    <div v-else-if="currentTotalKeyNum > keysList.length" class="rdm-keylist__more is-done">
                        已加载全部 {{ keysList.length }} 个匹配 key
                    </div>
                </div>
            </section>

            <!-- 工作区 -->
            <main class="rdm-workspace">
                <div class="rdm-loading" v-if="keyLoading">
                    <div class="rdm-loading__box">
                        <span class="rdm-spinner"></span>
                        正在读取
                        <span class="key">{{ currentLoadingKey }}</span>
                    </div>
                </div>

                <div class="rdm-tabs"
                    v-if="currentConnectionId && currentDbIndex > -1 && typeof tabs[getTabsKey()] !== 'undefined' && !isEmptyObj(tabs[getTabsKey()]['keys'])">
                    <Tabs @on-tab-remove="handleTabRemove" type="line" :value="currentKey"
                        :animated="false">
                        <TabPane v-for="(data, key) in tabs[getTabsKey()]['keys']" closable :name="key" :key="key"
                            :label="isQtWebView() ? key : smllKey(key)">
                            <!-- 工具条: key 元信息 + 操作 -->
                            <div class="rdm-toolbar">
                                <div class="rdm-toolbar__key">
                                    <span class="rdm-tag" :class="'rdm-tag--' + (data.type || 'default')">{{ data.type }}</span>
                                    <span class="key-text" :title="key">{{ key }}</span>
                                </div>
                                <span class="rdm-chip"><span class="label">TTL</span>{{ data.ttl }}</span>
                                <span class="rdm-chip" v-if="data.count !== undefined">
                                    <span class="label">Size</span>{{ data.count }}
                                </span>
                                <div class="rdm-toolbar__spacer"></div>
                                <div class="rdm-toolbar__ops">
                                    <Button size="small" :loading="buttonLoading" icon="md-refresh" @click="flushKey(key)">刷新</Button>
                                    <span class="op-sep"></span>
                                    <Button size="small" :loading="buttonLoading" icon="md-create" @click="renameKey(key)">重命名</Button>
                                    <Button size="small" :loading="buttonLoading" icon="md-timer" @click="setTTL(key, data)">TTL</Button>
                                    <Button size="small" :loading="buttonLoading" icon="md-swap" @click="showMoveKeyModal(key)">Move</Button>
                                    <span class="op-sep"></span>
                                    <Button size="small" class="is-danger" :loading="buttonLoading" icon="md-trash"
                                        @click="removeKey(key)">删除</Button>
                                </div>
                            </div>

                            <!-- string 类型 -->
                            <div v-if="data.type === 'string'" class="rdm-editor">
                                <div class="rdm-editor__head">
                                    <span class="label">值</span>
                                    <span class="hint">
                                        <template v-if="data.data">{{ data.data.length }} 字符</template>
                                        <template v-else>空字符串</template>
                                    </span>
                                    <span class="spacer"></span>
                                    <span class="hint">编辑后点击保存生效</span>
                                </div>
                                <div class="rdm-editor__body">
                                    <codemirror v-model="data.data" ref="stringCodeMirror" :options="editorOpt" />
                                </div>
                                <div class="rdm-editor__foot">
                                    <span class="hint">修改后需手动保存</span>
                                    <Button size="small" type="primary" icon="md-checkmark" @click="updateValue(key, data, 'value')"
                                        :loading="buttonLoading">保存修改</Button>
                                </div>
                            </div>

                            <!-- 集合类型 -->
                            <div v-else class="rdm-split">
                                <div class="rdm-split__main">
                                    <div class="rdm-tablewrap">
                                        <Table :highlightRow="false" @on-row-click="(row, index) => getRowData(row, index, key, data)"
                                            ref="currentRowTable" :columns="getColumns(data.type)"
                                            :row-class-name="rowClassName"
                                            :data="formatItem(data.type, data.data, data.current, key)" />
                                    </div>
                                    <!-- 选中行的完整内容编辑区 -->
                                    <div class="rdm-roweditor">
                                        <div class="rdm-roweditor__head">
                                            <span class="title">行内容</span>
                                            <span class="row-key" v-if="currentSelectRowData.key">field: {{ currentSelectRowData.key }}</span>
                                            <span class="spacer"></span>
                                            <Button size="small" type="primary" icon="md-checkmark"
                                                @click="updateValue(key, data, 'updateRowValue')" :loading="buttonLoading">
                                                保存修改</Button>
                                        </div>
                                        <div v-if="!currentSelectRowData.key" class="rdm-roweditor__hint">
                                            在上方表格中点击一行, 这里可以编辑该行的完整内容
                                        </div>
                                        <codemirror v-else ref="otherCodeMirror" v-model="currentSelectRowData.value"
                                            :options="editorOpt" />
                                    </div>
                                </div>
                                <div class="rdm-split__side">
                                    <div class="rdm-sideblock">
                                        <div class="rdm-sideblock__title">
                                            <span>操作</span>
                                            <Icon type="md-options" />
                                        </div>
                                        <div class="stack">
                                            <Alert v-if="data.count > pageSize" type="warning">
                                                共 {{ data.count }} 条，分页浏览（每页 {{ pageSize }} 条）
                                            </Alert>
                                            <Button long size="small" icon="md-add" @click="addRow(key, data)">插入一行</Button>
                                            <Button long size="small" icon="md-remove" @click="removeRow(key, data)">删除选中行</Button>
                                        </div>
                                    </div>
                                    <div class="rdm-sideblock">
                                        <div class="rdm-sideblock__title">
                                            <span>分页 / 检索</span>
                                            <Icon type="md-funnel" />
                                        </div>
                                        <div class="stack">
                                            <Input placeholder="检索内容, 回车或停顿即生效" v-model="searchKey"
                                                @on-enter="applySearch(key)" @on-change="onSearchChange(key)" clearable />
                                            <Page v-if="data.count > 0" :current="data.current" :page-size="pageSize"
                                                :total="data.count" :transfer="true"
                                                @on-change="(page) => changePage(page, data, key)" simple
                                                style="text-align:center" />
                                            <span class="page-hint">
                                                <template v-if="searchKey">
                                                    匹配 {{ data.count || 0 }} 条 · 第 {{ data.current || 1 }} / {{ Math.max(1, Math.ceil((data.count || 0) / pageSize)) }} 页
                                                </template>
                                                <template v-else>
                                                    第 {{ data.current || 1 }} 页 · 共 {{ Math.max(1, Math.ceil((data.count || 0) / pageSize)) }} 页
                                                </template>
                                            </span>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </TabPane>
                    </Tabs>
                </div>

                <!-- 空状态 -->
                <div v-else class="rdm-empty">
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

                <!-- 发布订阅浮层 -->
                <div class="rdm-overlay" v-if="currentConnectionId !== '' && pubsubModal">
                    <div class="rdm-overlay__head">
                        <span class="title"><Icon type="md-radio" /> 发布订阅</span>
                        <span class="desc">订阅频道消息并将内容发布到指定频道</span>
                        <span class="spacer"></span>
                        <Button size="small" icon="md-close" @click="pubsubModal = false">关闭</Button>
                    </div>
                    <div class="rdm-pubsub">
                        <div class="rdm-pubsub__bar">
                            <div class="field">
                                <span class="field__label">已订阅频道</span>
                                <Select v-model="selectedChannel" placeholder="选择已订阅频道"
                                    :disabled="customChannel !== ''">
                                    <Option v-for="(item, index) in channels" :key="'channel_' + index" :label="item"
                                        :value="item"></Option>
                                </Select>
                            </div>
                            <div class="field field--channel">
                                <span class="field__label">自定义频道</span>
                                <Input v-model="customChannel" placeholder="优先于左侧选择" />
                            </div>
                            <div class="field field--msg">
                                <span class="field__label">消息内容</span>
                                <Input :name="currentConnection + 'input'" @keyup.enter.native="sendToChannel"
                                    v-model="channelMsg" placeholder="输入要发布的消息，回车发送" />
                            </div>
                            <Button type="primary" icon="md-send" @click="sendToChannel">发布</Button>
                        </div>
                        <ul class="rdm-pubsub__log">
                            <li v-for="(item, index) in chanMegs[getPubSubTabKey()]" :key="index">{{ item }}</li>
                            <li v-if="!chanMegs[getPubSubTabKey()] || chanMegs[getPubSubTabKey()].length === 0"
                                style="background:transparent;box-shadow:none;color:#98a2b3;">暂无消息，等待订阅频道推送...</li>
                        </ul>
                    </div>
                </div>

                <!-- 服务信息浮层 -->
                <div class="rdm-overlay" v-if="currentConnectionId !== '' && infoModal">
                    <div class="rdm-overlay__head">
                        <span class="title"><Icon type="md-pulse" /> 服务监控</span>
                        <span class="desc">{{ currentConnection }}</span>
                        <span class="spacer"></span>
                        <Button size="small" icon="md-close" @click="infoModal = false">关闭</Button>
                    </div>
                    <div class="rdm-overlay__body">
                        <info-tabs ref="infoTabs" :current-connection-id.sync="currentConnectionId"
                            :current-connection-index="currentDbIndex" />
                    </div>
                </div>
            </main>
        </div>

        <!-- ============ 状态栏 ============ -->
        <footer class="rdm-statusbar" v-if="!isQtWebView()">
            <span class="rdm-statusbar__item">
                <span class="dot"></span>
                {{ currentConnectionId !== '' ? '已连接' : '待连接' }}
            </span>
            <span class="rdm-statusbar__item" v-if="currentConnection !== ''">
                <Icon type="md-server" /> {{ currentConnection }}
            </span>
            <span class="rdm-statusbar__item" v-if="currentDbIndex > -1">
                <Icon type="md-albums" /> <code>DB {{ currentDbIndex }}</code>
            </span>
            <span class="rdm-statusbar__spacer"></span>
            <span class="rdm-statusbar__item" v-if="keysList.length">已加载 <code>{{ keysList.length }}</code> keys</span>
            <span class="rdm-statusbar__item">Redis Manager</span>
        </footer>

        <!-- ============ 弹窗 ============ -->
        <Modal v-model="connectionModal" width="440">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-link" /> 配置 Redis 连接
            </div>
            <div>
                <Form :model="formItem" :label-width="72" class="rdm-modal-form">
                    <FormItem label="名称">
                        <Input v-model="formItem.title" placeholder="连接名称"></Input>
                    </FormItem>
                    <Row :gutter="12">
                        <Col span="15">
                        <FormItem label="地址">
                            <Input v-model="formItem.ip" placeholder="127.0.0.1">
                            <span slot="prepend">HOST</span>
                            </Input>
                        </FormItem>
                        </Col>
                        <Col span="9">
                        <FormItem label="端口">
                            <Input v-model="formItem.port" placeholder="6379"></Input>
                        </FormItem>
                        </Col>
                    </Row>
                    <FormItem label="账号">
                        <Input v-model="formItem.username" placeholder="可选，Redis &lt; 6.0 不支持"></Input>
                    </FormItem>
                    <FormItem label="密码">
                        <Input v-model="formItem.auth" type="password" placeholder="可选，授权密码"></Input>
                    </FormItem>
                    <FormItem label="访问模式">
                        <Checkbox v-model="formItem.readonly">只读模式（屏蔽写操作）</Checkbox>
                    </FormItem>
                </Form>
            </div>
            <div slot="footer" class="rdm-modal-footer">
                <Button type="text" :loading="modal_loading" @click="connectionTestHandler()">测试连接</Button>
                <Button @click="connectionModal = false">取消</Button>
                <Button type="primary" :loading="modal_loading" @click="connectionSaveHandler()">保存并连接</Button>
            </div>
        </Modal>

        <Modal v-model="ttlModal" width="400" :loading="modal_loading">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-timer" /> 设置过期时间
            </div>
            <Form :label-width="64" class="rdm-modal-form">
                <FormItem label="KEY">
                    <Input :value="ttlValue.key" readonly></Input>
                </FormItem>
                <FormItem label="TTL">
                    <Input v-model="ttlValue.data.ttl" placeholder="-1 表示永不过期，单位秒"></Input>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="ttlModal = false">取消</Button>
                <Button type="primary" :loading="modal_loading"
                    @click="updateValue(ttlValue.key, ttlValue.data, 'ttl')">确定</Button>
            </div>
        </Modal>

        <Modal v-model="renameModal" width="400">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-create" /> 重命名 KEY
            </div>
            <Form :label-width="80" class="rdm-modal-form">
                <FormItem label="当前名称">
                    <Input v-model="renameValue.old" readonly></Input>
                </FormItem>
                <FormItem label="新名称">
                    <Input v-model="renameValue.new" placeholder="请输入新的 key 名称"></Input>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="renameModal = false">取消</Button>
                <Button type="primary" :loading="modal_loading" @click="renameKey(renameValue)">确定</Button>
            </div>
        </Modal>

        <Modal v-model="addKeyModal" width="620">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-add-circle" /> 新增 KEY
            </div>
            <Form :label-width="70" class="rdm-modal-form">
                <FormItem label="KEY">
                    <Input v-model="newValue.key" placeholder="请输入 key 名称"></Input>
                </FormItem>
                <FormItem label="类型">
                    <RadioGroup v-model="newKeyType" type="button" size="small">
                        <Radio label="string"></Radio>
                        <Radio label="list"></Radio>
                        <Radio label="set"></Radio>
                        <Radio label="zset"></Radio>
                        <Radio label="hash"></Radio>
                        <Radio label="stream"></Radio>
                        <Radio label="JSON" disabled></Radio>
                        <Radio label="RediSearch" disabled></Radio>
                    </RadioGroup>
                </FormItem>
                <FormItem label="SCORE" v-if="newKeyType === 'zset'">
                    <Input v-model="newValue.keyorscore" placeholder="分值"></Input>
                </FormItem>
                <FormItem label="HASH KEY" v-if="newKeyType === 'hash'">
                    <Input v-model="newValue.keyorscore" placeholder="field"></Input>
                </FormItem>
                <FormItem label="ID" v-if="newKeyType === 'stream'">
                    <Input v-model="newValue.keyorscore" placeholder="*(自动生成)"></Input>
                </FormItem>
                <FormItem label="VALUE">
                    <Input v-model="newValue.data" type="textarea" :autosize="{ minRows: 6, maxRows: 6 }"></Input>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="addKeyModal = false">取消</Button>
                <Button type="primary" :loading="buttonLoading" @click="addNewKey">创建</Button>
            </div>
        </Modal>

        <Modal v-model="addRowModal" width="440">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-add" /> 插入一行
                <small>{{ rowValue.key }}</small>
            </div>
            <div>
                <Input v-model="rowValue.newRowKey" style="margin-bottom: 8px" v-if="rowValue.data.type === 'hash'"
                    placeholder="请输入新 key"></Input>
                <Input v-model="rowValue.newRowKey" style="margin-bottom: 8px" v-if="rowValue.data.type === 'zset'"
                    placeholder="请输入分值"></Input>
                <Input v-model="rowValue.newRowKey" style="margin-bottom: 8px" v-if="rowValue.data.type === 'stream'"
                    placeholder="请输入新 ID：*(自动生成)"></Input>
                <Input v-model="rowValue.newRowValue" type="textarea" :autosize="{ minRows: 4, maxRows: 8 }"
                    placeholder="请输入数据"></Input>
            </div>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="addRowModal = false">取消</Button>
                <Button type="primary" :loading="modal_loading"
                    @click="updateValue(rowValue.key, rowValue, 'addrow')">确定</Button>
            </div>
        </Modal>

        <Modal v-model="confirmModal" width="400">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-alert" /> 操作确认
            </div>
            <p style="color:#475467;line-height:1.8;">{{ confirmModalText }}</p>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="confirmModal = false">取消</Button>
                <Button type="error" @click="confirmModalEvent">确定</Button>
            </div>
        </Modal>

        <Modal class="showJsonModal" v-model="showJsonModal" fullscreen footer-hide>
            <VueTerminal v-if="showJsonModal" ref="child" v-bind:id="currentConnectionId" v-bind:index="currentDbIndex"
                @command="onCliCommand" console-sign="redis-cli $" style="height: 100%; font-size:14px;">
            </VueTerminal>
        </Modal>

        <Modal v-model="moveKey.modal" :loading="modal_loading">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-swap" /> 移动 KEY 到其它 DB
            </div>
            <div style="padding: 8px 0 20px">
                <Form :label-width="50">
                    <FormItem label="DB">
                        <Select v-model="moveKey.db" placeholder="选择目标 DB">
                            <Option v-for="index in connectionDbNums[currentConnectionId]" :key="index - 1"
                                :value="index - 1" :disabled="index - 1 == currentDbIndex">
                                DB({{ index - 1 }})
                            </Option>
                        </Select>
                    </FormItem>
                </Form>
            </div>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="moveKey.modal = false">取消</Button>
                <Button type="primary" :loading="modal_loading" @click="moveKeyOk">确定</Button>
            </div>
        </Modal>

    </div>
</template>
<script>
import Vue from 'vue'
import { codemirror } from 'vue-codemirror'
import VueTerminal from '../../vue-terminal-ui'
import Api from '../api'
import $ from 'jquery'
import CryptoJS from 'crypto-js'

import InfoTabs from './components/infoTabs'
import VirtualList from './components/VirtualList'
import AddRowModal from './components/modals/addRowModal'

import 'codemirror/lib/codemirror.css'
import 'codemirror/theme/idea.css'

import 'codemirror/mode/javascript/javascript.js'

// 全屏模式
import 'codemirror/addon/display/fullscreen.js'
import 'codemirror/addon/display/fullscreen.css'

// 括号匹配
import 'codemirror/addon/edit/matchbrackets.js'

// 自动补全
import 'codemirror/addon/hint/show-hint.css'
import 'codemirror/addon/hint/show-hint.js'
import 'codemirror/addon/hint/anyword-hint.js'

// 支持代码折叠
import 'codemirror/addon/fold/foldgutter.css'
import 'codemirror/addon/fold/foldcode.js'
import 'codemirror/addon/fold/foldgutter.js'
import 'codemirror/addon/fold/brace-fold.js'
import 'codemirror/addon/fold/comment-fold.js'

export default {
    name: 'MainPage',
    components: {
        AddRowModal,
        codemirror,
        VueTerminal,
        InfoTabs,
        VirtualList
    },
    data() {
        return {
            editorOpt: {
                tabSize: 4,
                mode: 'text/javascript',
                theme: 'idea',
                lineNumbers: true,
                fullScreen: false,
                line: true,
                smartIndent: true,
                matchBrackets: true,
                extraKeys: { 'Ctrl-Space': 'autocomplete' },
                lineWrapping: true,
                viewportMargin: 20, // 内容撑满可视区, 超出由 CodeMirror 内部滚动
                foldGutter: true,
                gutters: ['CodeMirror-linenumbers', 'CodeMirror-foldgutter']
            },
            keysList: [], // DB的key列表
            keyCache: {}, // 分页解析结果缓存, 避免每次渲染/翻页都全量 parse
            searchCacheFlag: {}, // 每个 key 的缓存版本号, 数据变更后自增使缓存失效
            hoverKey: '', // 树节点 hover 状态, 控制删除按钮显隐
            keyCursor: '0', // key 列表 SCAN 游标, '0' 表示已到末尾
            keyPageSize: 3000, // 单次拉取的 key 数量
            pageSize: 50, // 集合类型内容分页大小, 必须与后端 contentPageSize 一致
            activeKeyIndex: -1, // 当前选中的 key 在列表中的下标
            connectionDbNums: {},
            customChannel: '',
            chanMegs: {}, // 消息内容
            channelMsg: '',
            selectedChannel: '',
            pubsubModal: false,
            showJsonModal: false,
            terminalTabs: {},
            cliOpen: false,
            channels: [],
            newKeyType: 'string',
            searchKey: '',
            textType: false,
            currentConnectionId: '',
            buttonLoading: false,
            currentKey: '',
            currentConnection: '',
            currentTitle: '',
            currentDbIndex: -1,
            currentSelectRowData: {}, // 用于行列选择
            currentHandleNodeData: {}, // 用于基于当前操作数据的节点
            formItem: { title: '新服务器', ip: '127.0.0.1', port: '6379', auth: '', readonly: false, username: '' },
            ttlModal: false,
            ttlValue: { 'data': {}, 'key': '' },
            rowValue: { 'data': {}, 'key': '', 'score': 100, 'newRowKey': '', 'newRowValue': '' },
            newValue: { 'data': '', 'key': '', 'keyorscore': '', 'db': -1, 'redis_id': 0 },
            sk: '',
            infoModal: false,
            connectionListData: [],
            connectionTreeList: [],
            currentLoadingKey: '缓存',
            tabs: {},
            connectionModal: false,
            renameModal: false,
            renameValue: { 'new': '', 'old': '' },
            addKeyModal: false,
            addRowModal: false,
            modal_loading: false,
            buttonProps: { 'size': 'small' },
            keyLoading: false,
            confirmModal: false,
            confirmModalText: '',
            confirmModalEvent: () => {
            },
            keyFilter: '', // key过滤
            currentTotalKeyNum: 0, // 当前DB的key总数, 结合filter
            currentDbNode: null, // 当前打开的DB节点
            screenWidth: 0,
            screenHeight: 0,
            moveKey: { db: -1, modal: false, key: '' },
            pubsubReconnectTimer: null, // websocket 重连定时器
            keyLoadSeq: 0, // key 列表请求序号, 用于丢弃过期响应
            contentPages: {}, // 每个 key 的翻页游标 { anchor, history }, 集合靠锚点翻页
            contentLoadSeq: 0, // 集合翻页请求序号
            searchTimers: {}, // 检索输入去抖
            keyFilterTimer: null,
            searchApplied: {}, // 已生效的检索词, 用于判断是否需要重置到第一页
            pubsubRetry: 0,
            pubsubSubscribedId: '' // 已在 websocket 上订阅的连接 id
        }
    },
    computed: {
        keyFilterPlaceholder() {
            return '按模式过滤整个 DB, 例如 user:*'
        },
        filteredKeys() {
            // key 列表已在服务端按 MATCH 过滤并分页, 这里不再二次过滤:
            // 本地再筛一遍会让"加载更多"的进度和实际展示对不上
            return this.keysList
        }
    },
    mounted() {
        window.isQtWebView = false
        if (!window.require) {
            this.initWs(() => {
                this.getConnectionList()
                this.channelWs()
            })
        } else {
            this.initWs()
            window.setTimeout(() => {
                this.getConnectionList()
                this.channelWs()
            }, 300)
        }
        if (this.isQtWebView()) {
            window.changeValue = (nodes) => {
                this.selectChange(nodes)
            }
            window.removeKey = (key) => {
                this.removeKey(key)
            }
            window.showSlowLog = (serverIdx) => {
                this.currentConnectionId = serverIdx
                this.openInfoTab()
            }
            window.flushDB = (serverIdx, dbIdx) => {
                this.currentConnectionId = serverIdx
                this.currentDbIndex = dbIdx
                Api.flushDB({
                    id: serverIdx,
                    index: dbIdx
                }, (res) => {
                    this.confirmModal = false
                    this.clearCurrentTabs()
                })
            }
            window.showAddKeyModal = (serverIdx, dbIdx) => {
                this.newValue.db = dbIdx
                this.newValue.redis_id = serverIdx
                this.newValue.key = ''
                this.newValue.keyorscore = ''
                this.newValue.data = ''
                this.addKeyModal = true
                this.currentHandleNodeData = { data: {} }
            }
            window.showCliModal = (serverIdx, dbIdx) => {
                this.showJsonModal = false
                this.currentConnectionId = serverIdx
                this.currentDbIndex = dbIdx
                this.showJsonModal = true
            }
        }
    },
    methods: {
        changePage(page, data, key) {
            if (!data || data.current === page) return
            // 切换页时清掉上一页的选中行, 避免删除操作作用到别的行的数据
            this.currentSelectRowData = {}
            this.loadKeyPage(key, page)
        },
        // 每页的翻页游标保存在 contentPages[key] 里。
        // SCAN 族的结果是无序随机的, 不能用"跳过前 N 个"来翻页(会重复/漏数据),
        // 所以翻下一页靠锚点(上一页最后一条), 翻上一页靠回退历史游标。
        contentPager(key) {
            if (!this.contentPages[key]) {
                this.$set(this.contentPages, key, { history: [] })
            }
            return this.contentPages[key]
        },
        resetContentPager(key) {
            this.$set(this.contentPages, key, { history: [] })
        },
        // 按页拉取集合内容: 分页与检索都在服务端完成, 不用把整个 list/hash 搬到浏览器
        loadKeyPage(key, page, opts) {
            if (!key) return
            const options = opts || {}
            const data = this.tabs[this.getTabsKey()] && this.tabs[this.getTabsKey()].keys[key]
            const curPage = (data && data.current) || 1
            const pager = this.contentPager(key)
            let anchor = ''
            if (options.anchor !== undefined) {
                anchor = options.anchor
            } else if (page > 1) {
                // 下一页: 上一页返回的锚点; 上一页: 历史里记录的锚点
                anchor = page === curPage + 1
                    ? ((data && data.anchor) || '')
                    : (pager.history[page - 2] || '')
            }
            this.keyLoading = true
            this.currentLoadingKey = key
            Api.connectionServer({
                id: this.currentConnectionId,
                index: this.currentDbIndex,
                action: 'get_value',
                key: key,
                current: page,
                search: this.searchKey,
                anchor: anchor,
                anchorKey: key
            }, (res) => {
                this.keyLoading = false
                if (res.status === 5000) {
                    this.$Message.error(res.msg)
                    return
                }
                if (res.status === 5001) {
                    this.deleteTabKey(key)
                    return
                }
                if (!this.tabs[this.getTabsKey()]) {
                    this.$set(this.tabs, this.getTabsKey(), { keys: {} })
                }
                const fresh = res.data || {}
                // 服务端可能因为数据变少回落了页码, 以它返回的为准
                fresh.current = fresh.current || page
                if (page > curPage) {
                    pager.history.push(anchor)
                } else if (page < curPage) {
                    pager.history.pop()
                }
                // 翻页是连点的常见场景, 用序号丢掉过期响应
                const seq = ++this.contentLoadSeq
                this.$nextTick(() => {
                    if (seq !== this.contentLoadSeq) return
                    this.$set(this.tabs[this.getTabsKey()].keys, key, fresh)
                    this.invalidateCache(key)
                })
            })
        },
        // 检索: 命中结果由服务端全量计算, 前端只管展示总数与分页
        applySearch(key) {
            this.resetContentPager(key)
            this.loadKeyPage(key, 1, { anchor: '' })
        },
        onSearchChange(key) {
            if (this.searchTimers[key]) window.clearTimeout(this.searchTimers[key])
            // 输入停顿再打后端, 避免每敲一个字符发一次全量扫描
            this.searchTimers[key] = window.setTimeout(() => {
                this.searchTimers[key] = null
                this.applySearch(key)
            }, 320)
        },
        showMoveKeyModal(key) {
            this.moveKey.modal = true
            this.moveKey.key = key
        },
        moveKeyOk() {
            if (this.moveKey.db < 0) {
                this.$Message.error('请选择目标DB')
                return
            }
            if (this.moveKey.db === this.currentDbIndex) {
                this.$Message.error('目标库与当前库相同')
                return
            }
            this.modal_loading = true
            Api.moveKey({ id: this.currentConnectionId, index: this.currentDbIndex, key: this.moveKey.key, todb: this.moveKey.db }, (data) => {
                this.modal_loading = false
                if (data.status !== 200) {
                    this.$Message.error(data.msg)
                    return
                }
                // 移走后当前库已无此 key, 同步移除标签与列表项
                const movedKey = this.moveKey.key
                this.handleTabRemove(movedKey)
                const index = this.keysList.indexOf(movedKey)
                if (index > -1) {
                    this.keysList.splice(index, 1)
                    this.updateDbKeyCount('sub')
                }
                // 目标库多了一个 key, 节点计数同步 +1, 否则要重新展开才准
                this.updateDbKeyCount(1, this.moveKey.db)
                this.moveKey.modal = false
                this.moveKey.db = -1
                this.moveKey.key = ''

                // TODO 从列表内删除此KEY
                this.$Message.success(data.msg)
            });
        },
        showCliModal() {
            this.showJsonModal = true
        },
        async dumpKey(key) {
            const data = await Api.dumpKey({ id: this.currentConnectionId, index: this.currentDbIndex, key: key });
            console.log(data)
        },
        renameKey(key) {
            if (typeof key === 'object') {
                Api.renameKey({
                    id: this.currentConnectionId,
                    index: this.currentDbIndex,
                    key: this.renameValue.old,
                    newKey: this.renameValue.new
                }, (data) => {
                    if (data.status === 200) {
                        this.renameModal = false
                        const oldKey = this.renameValue.old
                        const newKey = this.renameValue.new
                        const index = this.keysList.indexOf(oldKey)
                        if (index > -1) {
                            this.keysList.splice(index, 1, newKey)
                        }
                        const tab = this.tabs[this.getTabsKey()]
                        if (tab && tab.keys && tab.keys[oldKey]) {
                            const value = tab.keys[oldKey]
                            this.$delete(tab.keys, oldKey)
                            this.$set(tab.keys, newKey, value)
                            if (this.currentKey === oldKey) this.currentKey = newKey
                        }
                        if (index > -1) {
                            this.selectKey(index, newKey)
                        }
                        this.renameValue = { 'old': '', 'new': '' }
                    } else {
                        this.$Message.error(data.msg)
                    }
                })
            } else {
                this.renameModal = true
                this.renameValue.old = key
                this.renameValue.new = ''
            }
        },
        isQtWebView() {
            return window.isQtWebView
        },
        // 标签页用的短标题: 普通 key 保留头部与尾部, DB 标题保留括号里的数量
        smllKey(str) {
            const text = String(str || '')
            const max = 26
            if (text.length <= max) return text
            const tail = text.indexOf('(') > -1 ? text.lastIndexOf('(') : text.length
            return text.substring(0, max - 6) + '…' + text.substring(Math.max(tail, max - 6))
        },
        channelWs() {
            let that = this
            if (!window.require) {
                this.bindPubSubSocket()
            } else {
                window.astilectron.onMessage((message) => {
                    if (!that.chanMegs.hasOwnProperty(message.id + '')) {
                        that.chanMegs[message.id + ''] = []
                    }
                    that.chanMegs[message.id + ''].unshift('[ ' + message.time + ' ]  收到频道(' + message.channel + ') 的消息:  ' + message.data)
                    that.chanMegs = Object.assign({}, that.chanMegs)
                })
            }
        },
        // 订阅用的 websocket: 断线后自动重连, 并把当前连接重新订阅上
        bindPubSubSocket() {
            const ws = window.$websocket
            if (!ws) return
            ws.onmessage = (event) => {
                let data
                try {
                    data = JSON.parse(event.data)
                } catch (e) {
                    return
                }
                const message = data
                const channel = this.customChannel !== '' ? this.customChannel : this.selectedChannel
                this.channelMsg = ''
                this.loadPubSubChannels()
                this.$Message.destroy()
                this.$Message.success('发送到channel:' + channel + '的消息成功')
                if (!this.chanMegs.hasOwnProperty(message.id + '')) {
                    this.$set(this.chanMegs, message.id + '', [])
                }
                this.chanMegs[message.id + ''].unshift('[ ' + message.time + ' ]  收到频道(' + message.channel + ') 的消息:  ' + message.data)
                this.chanMegs = Object.assign({}, this.chanMegs)
            }
            ws.onclose = () => {
                // 服务重启/网络抖动时, 原生 WS 会就此变成半死状态: 后续 send 全部静默失败
                this.schedulePubSubReconnect()
            }
            ws.onerror = () => {
                // onerror 之后一定会有 onclose, 这里只确保不抛出到控制台
            }
        },
        schedulePubSubReconnect() {
            if (this.pubsubReconnectTimer) return
            const delay = Math.min(1000 * Math.pow(2, this.pubsubRetry), 15000)
            this.pubsubRetry++
            this.pubsubReconnectTimer = window.setTimeout(() => {
                this.pubsubReconnectTimer = null
                this.reconnectPubSubSocket()
            }, delay)
        },
        reconnectPubSubSocket() {
            if (this.isQtWebView()) return
            const domain = process.env.NODE_ENV === 'production' ? window.location.origin : process.env.API_DOMAIN
            try {
                const wsToken = this.apiToken()
                window.$websocket = new WebSocket(
                    domain.replace('http', 'ws') + '/redis/connection/pubsub' + (wsToken ? '?api_token=' + encodeURIComponent(wsToken) : '')
                )
                window.$websocket.onopen = () => {
                    this.pubsubRetry = 0
                }
            } catch (e) {
                this.schedulePubSubReconnect()
                return
            }
            window.$websocket.onopen = () => {
                this.pubsubRetry = 0
                // 重连后服务端的订阅状态已失效, 重新订阅当前连接
                if (this.currentConnectionId !== '') this.resubscribePubSub()
            }
            this.bindPubSubSocket()
        },
        resubscribePubSub() {
            // 重连后服务端订阅状态已丢, 清掉本地标记重新订阅
            this.pubsubSubscribedId = ''
            this.ensurePubSubSubscribed()
            if (this.currentConnectionId !== '') this.loadPubSubChannels()
        },
        getPubSubTabKey() {
            return this.currentConnectionId + ''
        },
        getTerminalTitle() {
            return this.currentConnection
        },
        sendToChannel() {
            if (this.selectedChannel === '' && this.customChannel === '') {
                this.$Message.error('请选择channel或输入自定义频道')
            } else if (this.channelMsg !== '') {
                let channel = this.customChannel !== '' ? this.customChannel : this.selectedChannel
                if (!window.require) {
                    const ws = window.$websocket
                    if (!ws || ws.readyState !== 1) {
                        // socket 处于 CLOSING/CLOSED 时 send 会抛异常, 先重连再提示用户重发
                        this.$Message.error('消息通道已断开, 正在重连, 请稍后重试')
                        this.schedulePubSubReconnect()
                        return
                    }
                    ws.send(JSON.stringify(this.withApiToken({
                        id: this.currentConnectionId,
                        channel: channel,
                        msg: this.channelMsg
                    })))
                } else {
                    Api.pubSub({
                        id: this.currentConnectionId,
                        channel: channel,
                        msg: this.channelMsg
                    }, (data) => {
                        if (data.status === 200) {
                            this.channelMsg = ''
                            this.loadPubSubChannels()
                            this.$Message.destroy()
                            this.$Message.success('发送到channel:' + channel + '的消息成功')
                        } else {
                            this.$Message.error(data.msg)
                        }
                    })
                }
            }
        },
        openPubSubTab() {
            if (this.pubsubModal) {
                this.pubsubModal = false
                return
            }
            this.pubsubModal = true
            this.infoModal = false
            this.loadPubSubChannels()
        },
        openInfoTab() {
            if (this.infoModal) {
                this.infoModal = false
                return
            }
            this.infoModal = true
            this.pubsubModal = false
        },
        loadPubSubChannels() {
            // 这条请求走的是普通 POST, 服务端不会把它当成订阅者。
            // 必须先在 websocket 上订阅, 否则频道里的消息永远到不了前端。
            this.ensurePubSubSubscribed()
            Api.pubSub({
                id: this.currentConnectionId
            }, (data) => {
                if (data.status === 200) {
                    this.channels = data.data
                } else {
                    this.$Message.error(data.msg)
                }
            })
        },
        // 确保当前连接已在 websocket 侧建立订阅(PSubscribe *), 幂等
        ensurePubSubSubscribed() {
            if (this.isQtWebView()) return
            if (this.currentConnectionId === '') return
            const ws = window.$websocket
            if (!ws) return
            if (ws.readyState !== 1) {
                // 连接还没就绪: 交给重连逻辑, 连上后会自动补订阅
                this.schedulePubSubReconnect()
                return
            }
            if (this.pubsubSubscribedId === this.currentConnectionId) return
            this.pubsubSubscribedId = this.currentConnectionId
            ws.send(JSON.stringify(this.withApiToken({ id: this.currentConnectionId })))
        },
        isEmptyObj(obj) {
            if (!obj) return true
            for (const k in obj) return false
            return true
        },
        addNewKey() {
            this.modal_loading = true
            const param = {
                key: this.newValue.key,
                data: this.newValue.data,
                type: this.newKeyType,
                rowKey: this.newKeyType === 'zset' ? Number(this.newValue.keyorscore) : this.newValue.keyorscore,
                id: this.newValue.redis_id,
                index: this.newValue.db
            }
            Api.addKey(param, (res) => {
                this.currentConnectionId = this.newValue.redis_id
                this.currentDbIndex = this.newValue.db
                this.modal_loading = false
                if (typeof this.tabs[this.getTabsKey()] === 'undefined') {
                    this.$set(this.tabs, this.getTabsKey(), { keys: {} })
                }
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                } else {
                    this.$Message.success(res.msg)
                    this.addKeyModal = false
                    // 过滤态下不能把新 key 硬塞进列表: 列表里现在只有匹配的 key,
                    // 直接 push 会出现"搜 a 却列出 b"的错位。重新拉一次列表最稳。
                    const filtering = this.keyFilter.trim() !== ''
                    if (filtering) {
                        this.reloadKeys()
                        this.currentHandleNodeData = {}
                        return
                    }
                    // 新 key 直接进左侧列表, 避免新增后必须手动刷新整库
                    // 已存在的 key 只是被覆盖写入, 不应重复加行, 也不该抬总数
                    const existed = this.keysList.indexOf(param.key) > -1
                    if (!existed) {
                        this.keysList.push(param.key)
                        this.keyFilter = ''
                        this.currentTotalKeyNum++
                    }
                    const handleData = this.currentHandleNodeData.data
                    if (handleData && handleData.expand) {
                        this.append(this.currentHandleNodeData.data, param, 'addkey')  // 只有父节点展开的时候才添加节点
                    }
                    this.currentHandleNodeData = {}
                    if (!existed) this.updateDbKeyCount('add')
                }
            })
        },
        formatJson(data, key) {
            if (this.currentKey === key) {
                try {
                    return JSON.parse(data)
                } catch (e) {
                    this.$Message.error('内容无法解析为JSON')
                    this.textType = false
                }
            }
        },
        getRowData(data, index, key, tabData) {
            let fullValue = typeof data.fullValue === 'object' ? data.fullValue.value : data.fullValue
            fullValue = Array.isArray(data.fullValue) ? data.fullValue.join('\n') : data.fullValue
            // 选中行不能按下标记: 翻页/检索后下标对应的已经是另一条数据,
            // 删除和修改就会作用到看不见的那一行上
            this.currentSelectRowData = {
                value: fullValue,
                key: data.key,
                oldValue: fullValue,
                index: index,
                rowKey: data.key, // hash/stream 的 field/id, zset 的分数
                score: data.key, // zset 原有分值, 修改时用
                tabKey: key,
                type: (tabData && tabData.type) || '',
                page: (tabData && tabData.current) || 1
            }
        },
        // 选中行的底色跟着数据走, 而不是跟着行号走
        rowClassName(row) {
            const sel = this.currentSelectRowData
            if (!sel || !sel.tabKey) return ''
            if (sel.tabKey !== this.currentKey) return ''
            if (sel.rowKey !== undefined && sel.rowKey !== null) {
                return String(row.key) === String(sel.rowKey) ? 'rdm-row--active' : ''
            }
            return row.value === sel.value ? 'rdm-row--active' : ''
        },
        removeRow(key, data) {
            const row = this.currentSelectRowData
            if (!row || !row.key) {
                this.$Message.error('请先在表格中选择一行')
                return
            }
            this.buttonLoading = true
            const type = data.type
            // hash/stream 靠 field/id 定位, 其余类型靠值本身
            let delValue
            if (type === 'hash' || type === 'stream') {
                delValue = row.rowKey
            } else if (type === 'zset') {
                delValue = row.value
            } else {
                delValue = row.oldValue
            }
            Api.removeRow({
                key: key,
                data: delValue,
                rowkey: row.rowKey,
                type: type,
                id: this.currentConnectionId,
                index: this.currentDbIndex
            }, (res) => {
                this.buttonLoading = false
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                    return
                }
                this.currentSelectRowData = {}
                this.$Message.success(res.msg)
                // 不在本地摘数据: 删掉一条后这一页的补位、总数、命中数都要服务端重算,
                // 本地拼出来的列表和真实数据一定会走偏
                const page = (data && data.current) || 1
                this.reloadContentPage(key, data, type, page)
            })
        },
        // 数据变更后重新拉当前页; 命中变少导致页码越界时, 退到最后一页
        reloadContentPage(key, data, type, page) {
            const curTotal = (data && data.count) || 0
            let target = page
            if (type && curTotal > 0) {
                const guess = Math.max(0, curTotal - 1)
                const last = Math.max(1, Math.ceil(guess / this.pageSize))
                if (target > last) target = last
            }
            if (target !== ((data && data.current) || 1)) {
                this.resetContentPager(key)
            }
            this.loadKeyPage(key, target)
        },
        addRow(key, data) {
            this.addRowModal = true
            this.rowValue.key = key
            this.rowValue.data = data
            this.rowValue.newRowValue = ''
            this.rowValue.newRowKey = ''
        },
        setTTL(key, data) {
            this.ttlModal = true
            this.ttlValue.key = key
            this.ttlValue.data = data
        },
        // 行内容 / TTL / 增行的写操作: 先落库, 成功后再动本地状态。
        // 之前是"先改内存再请求", 服务端一报错(只读、字段冲突、类型不支持)界面就和真实数据对不上。
        updateValue(key, data, action) {
            const type = data.type || (data.data && data.data.type)
            const selectRow = this.currentSelectRowData
            let newRowValue = data.newRowValue
            let newRowKey = data.newRowKey
            let rowKey = null // hash 的 field
            let score = null // zset 的分值
            let oldScore = null

            if (action === 'ttl') {
                const ttl = Number(data.ttl)
                if (!isFinite(ttl) || ttl < -1) {
                    this.$Message.error('TTL 只能是 -1(永不过期) 或不小于 0 的秒数')
                    return
                }
            }

            if (action === 'updateRowValue') {
                if (!selectRow || !selectRow.key) {
                    this.$Message.error('请先在表格中选择一行')
                    return
                }
                if (type === 'stream') {
                    this.$Message.error('Stream 类型不支持修改')
                    return
                }
                if (!selectRow.value && selectRow.value !== '') {
                    this.$Message.error('请设置要修改的内容')
                    return
                }
                newRowValue = selectRow.value
                if (type === 'hash') {
                    rowKey = selectRow.rowKey
                } else if (type === 'zset') {
                    // zset 行的 key 是分值: 修改时成员不变, 分值以选中的原值为准
                    rowKey = selectRow.value
                    score = selectRow.rowKey
                    oldScore = selectRow.rowKey
                } else if (type === 'set') {
                    // set 靠"删旧值再写新值"实现, 旧值必须一起带上
                    rowKey = selectRow.oldValue
                } else if (type === 'list') {
                    rowKey = selectRow.index
                }
            }

            if (action === 'addrow') {
                const rows = (data.data && data.data.data) || []
                if (type === 'zset') {
                    if (newRowKey === '' || newRowKey === null || newRowKey === undefined || isNaN(Number(newRowKey))) {
                        this.$Message.error('请填写分值, 只能是数字')
                        return
                    }
                    for (let i = 0; i < rows.length; i++) {
                        if (String(rows[i].value) === String(data.newRowValue)) {
                            this.$Message.error('已存在相同的值')
                            return
                        }
                    }
                    score = String(newRowKey)
                } else if (type === 'hash') {
                    if (!newRowKey) {
                        this.$Message.error('请填写 field 名称')
                        return
                    }
                    rowKey = newRowKey
                } else if (type === 'stream') {
                    if (data.newRowValue.split('\n').length % 2 === 1) {
                        this.$Message.error('Stream 的字段与值必须成对填写')
                        return
                    }
                    score = newRowKey
                }
            }

            this.buttonLoading = true
            Api.updateKey({
                key: key,
                data: type === 'string' && action === 'value' ? data.data : newRowValue,
                type: type,
                ttl: Number(data.ttl),
                action: action,
                rowkey: type === 'list' ? rowKey : (rowKey || oldScore),
                score: score,
                id: this.currentConnectionId,
                index: this.currentDbIndex
            }, (res) => {
                this.buttonLoading = false
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                    return
                }
                this.addRowModal = false
                this.ttlModal = false
                this.$Message.success(res.msg)
                if (action === 'ttl' && data) {
                    // 工具条上的 TTL 是本地值, 落库成功后要同步, 否则还显示旧值
                    this.$set(data, 'ttl', Number(data.ttl))
                }
                if (action === 'value') {
                    this.invalidateCache(key)
                    return
                }
                this.currentSelectRowData = {}
                const page = (data && data.current) || 1
                if (action === 'addrow') {
                    // 新行落在末页, 跳过去让用户直接看到结果
                    const expect = (data.count || 0) + 1
                    const lastPage = Math.max(1, Math.ceil(expect / this.pageSize))
                    this.resetContentPager(key)
                    this.loadKeyPage(key, lastPage)
                    return
                }
                // 修改后重新拉当前页: 检索命中集合可能变化, 本地拼的数据一定会走偏
                this.reloadContentPage(key, data, type, page)
            })
        },
        removeKey(key, callback, tips) {
            this.confirmModalEvent = () => {
                this.buttonLoading = true
                Api.removeKey({
                    key: key,
                    id: this.currentConnectionId,
                    index: this.currentDbIndex
                }, (res) => {
                    this.confirmModal = false
                    this.buttonLoading = false
                    if (res.status !== 200) {
                        this.$Message.error(res.msg)
                        return
                    }
                    this.handleTabRemove(key)
                    if (callback) {
                        callback()
                    }

                    const index = this.keysList.indexOf(key)
                    if (index > -1) {
                        this.keysList.splice(index, 1)
                    }
                    this.updateDbKeyCount('sub')
                    // 删掉的是当前库的 key, 列表头的总数也要跟着走
                    if (this.currentTotalKeyNum > 0) this.currentTotalKeyNum--
                    this.activeKeyIndex = -1
                })
            }
            if (!this.isQtWebView()) {
                this.confirmModalText = '是否要删除"' + key + '"吗?'
                this.confirmModal = true
            } else {
                this.confirmModalEvent()
            }
        },
        flushKey(key) {
            this.buttonLoading = true
            const tab = this.tabs[this.getTabsKey()]
            const cur = (tab && tab.keys && tab.keys[key]) || {}
            Api.connectionServer({
                id: this.currentConnectionId,  // 连接数
                index: this.currentDbIndex,
                action: 'get_value',
                key: key,
                current: cur.current || 1,
                search: this.searchKey,
                anchor: cur.anchor || '',
                anchorKey: key
            }, (res) => {
                this.buttonLoading = false
                if (res.status === 5000) {
                    this.$Message.error(res.msg)
                    return
                } else if (res.status === 5001) {
                    this.deleteTabKey(key)
                    // key 已不存在于服务端, 列表里也一并摘掉, 别留个点不开的行
                    const index = this.keysList.indexOf(key)
                    if (index > -1) {
                        this.keysList.splice(index, 1)
                        if (this.activeKeyIndex === index) this.activeKeyIndex = -1
                        this.updateDbKeyCount('sub')
                        if (this.currentTotalKeyNum > 0) this.currentTotalKeyNum--
                    }
                    return
                }
                this.$set(this.tabs[this.getTabsKey()].keys, key, res.data)
                this.invalidateCache(key)
                this.currentKey = key
            })
        },
        handleTabRemove(key) {
            this.deleteTabKey(key)
            this.$delete(this.keyCache, key)
        },
        clearCurrentTabs() {
            const tab = this.tabs[this.getTabsKey()]
            if (tab) {
                this.$set(tab, 'keys', {})
            }
            this.keyCache = {}
            this.searchCacheFlag = {}
            this.contentPages = {}
            this.currentSelectRowData = {}
            this.activeKeyIndex = -1
            this.currentKey = ''
        },
        clearTerminal() {
            const content = window.document.querySelector('#terminal .content')
            if (content) content.innerHTML = ''
        },
        getTabsKey() {
            return this.currentConnectionId + '-' + this.currentDbIndex
        },
        selectKey(index, key) {
            this.activeKeyIndex = index
            this.selectChange([{
                title: key,
                index: this.currentDbIndex,
                redis_id: this.currentConnectionId,
                action: 'get_value'
            }])
        },
        selectChange(nodes, e) {
            if (!nodes || nodes.length === 0) return
            const node = nodes[0]
            // 树/列表选中态交给数据驱动, 不再直接改 DOM 节点样式
            if (this.keysList.indexOf(node.title) > -1) {
                this.activeKeyIndex = this.keysList.indexOf(node.title)
            }
            if (node.action !== 'get_value') return
            this.currentLoadingKey = node.title
            if (this.isQtWebView()) {
                this.currentConnectionId = node.redis_id
                this.currentConnection = node.index
            }
            this.currentConnectionId = node.redis_id
            this.currentDbIndex = node.index
            if (!this.tabs[this.getTabsKey()]) {
                this.$set(this.tabs, this.getTabsKey(), { keys: {} })
            }
            this.pubsubModal = false
            this.infoModal = false
            const key = node.title
            const tabKeys = this.tabs[this.getTabsKey()].keys
            let flag = !Object.keys(tabKeys).includes(key)
            if (this.isQtWebView()) {
                flag = this.currentKey !== key || !tabKeys[key]
            }
            if (flag) {
                if (node.prefix) {
                    this.currentTitle = node.prefix
                }
                this.keyLoading = true
                Api.connectionServer({
                    id: node.redis_id,  // 连接数
                    index: node.index,
                    action: node.action,
                    key: key
                }, (res) => {
                    this.keyLoading = false
                    if (res.status === 5000) {
                        this.$Message.error(res.msg)
                        return
                    } else if (res.status === 5001) {
                        this.deleteTabKey(key)
                        return
                    }
                    this.currentDbIndex = node.index
                    this.currentConnectionId = node.redis_id
                    if (typeof this.tabs[this.getTabsKey()] === 'undefined') {
                        this.$set(this.tabs, this.getTabsKey(), { keys: {} })
                    }
                    this.$set(this.tabs[this.getTabsKey()].keys, key, res.data)
                })
            }
            this.currentKey = key
            this.currentSelectRowData = {}
        },
        deleteTabKey(key) {
            const tab = this.tabs[this.getTabsKey()]
            if (!tab || !tab.keys) return
            this.$delete(tab.keys, key)
            if (this.currentKey === key) {
                this.currentKey = Object.keys(tab.keys)[0] || ''
            }
        },
        // 服务端已按页返回, 这里只做行数据整形 + 缓存, 避免每次重渲染都重新拼一遍
        formatItem(type, data, page, key) {
            if (!data) return []
            if (!page) page = 1
            const cacheKey = key + '|' + type + '|' + page + '|' + (this.searchCacheFlag[key] || 0) + '|' + this.searchKey
            if (this.keyCache[cacheKey]) return this.keyCache[cacheKey]
            // 检索已在服务端完成, 这里只做行数据整形 + 截断展示, 不再二次过滤
            const strlen = 80
            const clip = (text) => (text.length > strlen ? text.substr(0, strlen) + '...' : text)
            let res = []
            switch (type) {
                case 'hash':
                    // 后端返回 [field, value, field, value, ...] 扁平数组
                    for (let i = 0; i + 1 < data.length; i += 2) {
                        const field = data[i]
                        const value = data[i + 1]
                        res.push({ key: field, value: clip(value), fullValue: value })
                    }
                    break
                case 'stream':
                    data.forEach((item) => {
                        Object.keys(item).forEach((id) => {
                            const fields = item[id] || []
                            res.push({ key: id, value: fields.join(' '), fullValue: fields })
                        })
                    })
                    break
                case 'zset':
                    data.forEach((item) => {
                        res.push({ key: item.score, value: clip(item.value), fullValue: item })
                    })
                    break
                default:
                    data.forEach((item) => {
                        res.push({ value: clip(item), fullValue: item })
                    })
            }
            this.$set(this.keyCache, cacheKey, res)
            return res
        },
        // 数据变化后递增版本号, 让该 key 的解析缓存自动失效;
        // 顺手清掉这个 key 的历史缓存, 否则 keyCache 只涨不落
        invalidateCache(key) {
            this.$set(this.searchCacheFlag, key, (this.searchCacheFlag[key] || 0) + 1)
            const prefix = key + '|'
            Object.keys(this.keyCache).forEach((cacheKey) => {
                if (cacheKey.indexOf(prefix) === 0) this.$delete(this.keyCache, cacheKey)
            })
        },
        getColumns(type) {
            let cols = []
            switch (type) {
                case 'hash':
                    cols = [
                        {
                            type: 'index',
                            width: 60,
                            align: 'center'
                        },
                        {
                            title: 'KEY',
                            width: 160,
                            key: 'key'
                        },
                        {
                            title: 'VALUE',
                            key: 'value'
                        }
                    ]
                    break
                case 'stream':
                    cols = [
                        {
                            type: 'index',
                            width: 60,
                            align: 'center'
                        },
                        {
                            title: 'ID',
                            width: 160,
                            key: 'key'
                        },
                        {
                            title: 'CONTENT (field1 value1 [fieldN valueN]...)',
                            key: 'value'
                        }
                    ]
                    break
                case 'zset':
                    cols = [
                        {
                            type: 'index',
                            width: 60,
                            align: 'center'
                        },
                        {
                            title: 'VALUE',
                            width: 400,
                            key: 'value'
                        },
                        {
                            title: 'SCORE',
                            key: 'key',
                            sortable: true,
                            sortType: 'asc'
                        }
                    ]
                    break
                default:
                    cols = [
                        {
                            type: 'index',
                            width: 60,
                            align: 'center'
                        },
                        {
                            title: 'VALUE',
                            key: 'value'
                        }
                    ]
            }
            return cols
        },
        showLoginModal() {
            this.modal_loading = false
            this.connectionModal = true
        },
        connectionTestHandler() {
            this.modal_loading = true
            Api.connectionTest(this.formItem, (res) => {
                this.modal_loading = false
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                } else {
                    this.$Message.success(res.msg)
                }
            })
        },
        onCliCommand(data, resolve, reject) {
            setTimeout(() => {
                resolve('')
            }, 300)
        },
        initWs(callback) {
            if (callback) {
                window.astilectron = {}
                let domain = process.env.NODE_ENV === 'production' ? window.location.origin : process.env.API_DOMAIN

                const wsToken = this.apiToken()
                window.$websocket = new WebSocket(
                    domain.replace('http', 'ws') + '/redis/connection/pubsub' + (wsToken ? '?api_token=' + encodeURIComponent(wsToken) : '')
                )

                window.astilectron.fetch = (fn, url, data, c) => {
                    const progress = !url.endsWith('command') && !url.endsWith('info')
                    if (progress) {
                        this.$Progress.start()
                    }
                    // 服务端可能开启了接口令牌(-api-token), 开启时所有 /redis 请求都要带上
                    const token = this.apiToken()
                    const payload = token ? Object.assign({}, data || {}, { api_token: token }) : data
                    fn(domain + url, payload, (message) => {
                        this.buttonLoading = false
                        if (process) {
                            this.$Progress.finish()
                            this.$Message.destroy()
                        }
                        try {
                            if (typeof message === 'string') {
                                return c(JSON.parse(message))
                            } else {
                                return c(message)
                            }
                        } catch (e) {
                            console.error(e)
                            c(message)
                        }
                    })
                }

                window.astilectron.post = (url, data, c) => {
                    window.astilectron.fetch($.post, url, data, c)
                }

                window.astilectron.get = (url, data, c) => {
                    window.astilectron.fetch($.getJSON, url, data, c)
                }

                Vue.prototype.$Websocket = window.astilectron
                if (callback) callback()
            } else {
                window.document.addEventListener('astilectron-ready', () => {
                    window.astilectron.sendMessage('/gek', (message) => {
                        this.sk = JSON.parse(message).data
                        if (window.astilectron.post === undefined) {
                            window.astilectron.post = (url, data, c) => {
                                window.astilectron.sendMessage(url + this.encryptData(data), (message) => {
                                    this.buttonLoading = false
                                    this.$Message.destroy()
                                    try {
                                        if (typeof message === 'string') {
                                            c(JSON.parse(message))
                                        } else {
                                            c(message)
                                        }
                                    } catch (e) {
                                        console.error(e)
                                    }
                                })
                            }
                            window.astilectron.get = (url, data, c) => {
                                window.astilectron.sendMessage(url + this.encryptData(data), (message) => {
                                    this.buttonLoading = false
                                    this.$Message.destroy()
                                    try {
                                        if (typeof message === 'string') {
                                            return c(JSON.parse(message))
                                        } else {
                                            return c(message)
                                        }
                                    } catch (e) {
                                        console.error(e)
                                    }
                                })
                            }
                        }
                    })
                    Vue.prototype.$Websocket = window.astilectron
                })
            }
        },
        // apiToken 读一次就缓存: 令牌来自构建期变量或 localStorage, 不随请求变化
        apiToken() {
            if (typeof this._apiToken !== 'undefined') return this._apiToken
            let token = ''
            try {
                token = window.localStorage.getItem('rdm_api_token') || ''
            } catch (e) {
                token = ''
            }
            if (!token && typeof process !== 'undefined' && process.env) {
                token = process.env.API_TOKEN || ''
            }
            this._apiToken = token
            return token
        },
        // withApiToken 给请求数据补上令牌, 服务端没开令牌时多传一个字段无影响
        withApiToken(data) {
            const token = this.apiToken()
            if (!token) return data
            return Object.assign({}, data || {}, { api_token: token })
        },
        encryptData(data) {
            return data ? '___::___' + CryptoJS.AES.encrypt(JSON.stringify(data), this.sk).toString() : ''
        },
        decryptData(data) {
            return CryptoJS.AES.decrypt(data, this.sk).toString()
        },
        getConnectionList() {
            this.connectionTreeList = []
            this.connectionListData = []
            Api.connectionList((res) => {
                this.modal_loading = false
                if (res.status === 200) {
                    this.connectionListData = res.data
                    for (let i = 0; i < res.data.length; i++) {
                        this.connectionTreeList.push({
                            title: res.data[i].title,
                            expand: false,
                            loading: false,
                            action: 'dblist',
                            data: res.data[i],
                            render: this.connectionRenderFunc,
                            children: []
                        })
                    }
                }
            })
        },
        connectionRenderFunc(h, { root, node, data }) {
            return h('span', { class: 'node-row' }, [
                h('span', { class: 'node-label' }, [
                    h('Icon', { props: { type: 'md-server' } }),
                    h('span', { attrs: { title: data.title } }, data.title)
                ]),
                h('span', { class: 'node-actions' }, [
                    h('Button', {
                        attrs: { title: '断开连接' },
                        props: Object.assign({}, this.buttonProps, { icon: 'md-power' }),
                        on: {
                            click: () => {
                                if (data.children.length === 0) {
                                    this.$Message.error('连接未开启或已关闭')
                                    return
                                }
                                this.confirmModalText = '是否要断开数据库连接?'
                                this.confirmModal = true
                                this.confirmModalEvent = () => {
                                    this.confirmModal = false
                                    data.expand = false
                                    this.currentConnectionId = ''
                                    this.currentConnection = ''
                                    this.currentDbNode = null
                                    this.keyFilter = ''
                                    this.keysList = []
                                    this.clearAll(data)
                                }
                            }
                        }
                    }),
                    h('Button', {
                        attrs: { title: '删除连接' },
                        class: 'danger',
                        props: Object.assign({}, this.buttonProps, { icon: 'md-trash' }),
                        on: {
                            click: () => {
                                this.confirmModalText = '是否要删除"' + data.title + '"的连接信息?'
                                this.confirmModal = true
                                this.confirmModalEvent = () => {
                                    Api.removeConnection({ id: data.data.id }, (res) => {
                                        this.confirmModal = false
                                        if (res.status !== 200) {
                                            this.$Message.error(res.msg)
                                            return
                                        }
                                        let getIndex = -1
                                        for (let i in this.connectionTreeList) {
                                            if (this.connectionTreeList[i].nodeKey === node.nodeKey) {
                                                getIndex = i
                                                break
                                            }
                                        }
                                        if (getIndex > -1) {
                                            this.currentConnectionId = ''
                                            this.currentConnection = ''
                                            this.connectionTreeList.splice(getIndex, 1)
                                        }
                                    })
                                }
                            }
                        }
                    })
                ])
            ])
        },
        connectionList() {
            this.modal_loading = true
            Api.connectionList((res) => {
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                } else {
                    this.$Message.success(res.msg)
                }
            })
        },
        connectionSaveHandler() {
            this.modal_loading = true
            Api.connectionSave(this.formItem, (res) => {
                if (this.formItem.title === '') {
                    this.$Message.error('请填写服务器名称')
                    return false
                }
                this.modal_loading = false
                if (res.status !== 200) {
                    this.$Message.error(res.msg)
                } else {
                    // 添加数据到内容
                    this.formItem = {
                        title: '',
                        ip: '',
                        port: '6379',
                        auth: ''
                    }
                    this.$Message.success(res.msg)
                    this.connectionModal = false
                    this.connectionTreeList.push({
                        title: res.data.title,
                        expand: false,
                        loading: false,
                        action: 'dblist',
                        data: res.data,
                        render: this.connectionRenderFunc,
                        children: []
                    })
                }
            })
        },
        remove(root, node, data) {
            const parentKey = root.find(el => el === node).parent
            const parent = root.find(el => el.nodeKey === parentKey).node
            const index = parent.children.indexOf(data)
            parent.children.splice(index, 1)
        },
        append(data, param, action) {
            if (action === 'addkey') {
                const children = data.children || []
                children.push({
                    title: param.key,
                    redis_id: param.id,
                    action: 'get_value',
                    selected: false,
                    index: param.index,
                    render: this.keyRenderFunc
                })
                this.$set(data, 'children', children)
            }
        },
        clearAll(data) {
            this.$set(data, 'children', [])
            if (data) {
                data.count = 0
                data.title = 'DB' + data.db + ' (0)'
            }
        },
        // 更新 DB 节点上的 key 计数; dbIndex 不传时取当前库
        updateDbKeyCount(action, dbIndex) {
            const index = typeof dbIndex === 'number' ? dbIndex : this.currentDbIndex
            for (let i in this.connectionTreeList) {
                if (this.currentConnectionId !== this.connectionTreeList[i].data.id) continue
                const node = this.connectionTreeList[i].children[index]
                if (node && typeof node.count === 'number') {
                    node.count = action === 'add' ? node.count + 1 : node.count - 1
                    if (node.count < 0) node.count = 0
                    node.title = 'DB' + index + ' (' + node.count + ')'
                }
                break
            }
        },
        clickEvent(node) {
            if (!node) return
            this.currentDbNode = node
            const item = node.node
            // 切换 DB 前先把选中态切过去, 否则响应回来时 getTabsKey 仍指向旧 DB
            this.currentConnectionId = item.redis_id
            this.currentDbIndex = item.db
            this.keyCache = {}
            this.activeKeyIndex = -1
            this.keysList = []
            this.loadKeysPage(item, '0')
        },
        // 按游标逐页拉取 key, 首次只取一页; 需要更多时由用户主动加载
        loadKeysPage(item, cursor, append) {
            this.keyLoading = true
            // 快速连点不同库时, 慢响应会盖掉新库的列表, 用序号丢弃过期结果
            const seq = ++this.keyLoadSeq
            Api.connectionServer({
                id: item.redis_id,
                index: item.db,
                action: item.action,
                filter: this.keyFilter,
                cursor: cursor,
                size: this.keyPageSize
            }, (res) => {
                if (seq !== this.keyLoadSeq) return
                this.keyLoading = false
                if (!res || res.status !== 200) {
                    this.$Message.error((res && res.msg) || '读取 key 列表失败')
                    item.count = typeof item.count === 'number' ? item.count : 0
                    this.updateDbNodeTitle(item, item.count)
                    return
                }
                if (!this.tabs.hasOwnProperty(this.getTabsKey())) {
                    this.$set(this.tabs, this.getTabsKey(), { keys: {} })
                }
                const payload = res.data || {}
                const grouped = payload.keys || {}
                const keys = append ? this.keysList.slice() : []
                for (let i in grouped) {
                    for (let y = 0; y < grouped[i].length; y++) {
                        keys.push(grouped[i][y])
                    }
                }
                // 同一批 key 只保留一份: SCAN 在 rehash 期间可能重复返回同一个 key,
                // 也避免"加载更多"追加出重复行
                const seen = {}
                this.keysList = keys.filter((k) => {
                    if (seen[k]) return false
                    seen[k] = true
                    return true
                })
                this.keyCursor = payload.cursor || '0'
                this.currentTotalKeyNum = payload.count || this.keysList.length
                // DB 节点标题始终显示整库数量, 不要被过滤后的命中数污染
                if (!this.keyFilter.trim()) {
                    item.count = this.currentTotalKeyNum
                    this.updateDbNodeTitle(item, this.currentTotalKeyNum)
                }
            })
        },
        // 继续拉取下一页 key
        loadMoreKeys() {
            if (!this.currentDbNode || this.keyCursor === '0') return
            this.loadKeysPage(this.currentDbNode.node, this.keyCursor, true)
        },
        onKeyFilterChange() {
            // key 过滤走服务端 MATCH: 本地只筛已加载的那一页, 大库下等于没筛
            if (this.keyFilterTimer) window.clearTimeout(this.keyFilterTimer)
            this.keyFilterTimer = window.setTimeout(() => {
                this.keyFilterTimer = null
                this.reloadKeys()
            }, 320)
        },
        reloadKeys() {
            if (!this.currentDbNode) return
            const item = this.currentDbNode.node
            this.keyCache = {}
            this.activeKeyIndex = -1
            this.keysList = []
            this.keyCursor = '0'
            this.loadKeysPage(item, '0')
        },
        // 刷新 DB 节点标题里的 key 数量: "DB0 (12)" -> "DB0 (88)"
        updateDbNodeTitle(item, count) {
            if (!item) return
            const total = typeof count === 'number' ? count : item.count
            if (typeof total !== 'number') return
            item.count = total
            item.title = 'DB' + item.db + ' (' + total + ')'
        },
        // 展开失败的统一收尾: iView 的 Tree 只有在 callback 里才收起 loading,
        // 不回调就会永远转圈, 用户以为界面卡死
        abortLoad(item, callback, msg) {
            if (msg) this.$Message.error(msg)
            item.expand = false
            item.loading = false
            callback([])
        },
        loadData(item, callback) {
            switch (item.action) {
                case 'dblist':
                    Api.connectionServer({ id: item.data.id, action: item.action }, (res) => {
                        if (!res || res.status !== 200) {
                            this.abortLoad(item, callback, (res && res.msg) || '连接失败, 请检查服务是否可用')
                            return
                        } else {
                            item.loading = false
                            this.currentConnectionId = item.data.id
                            this.currentConnection = item.data.title
                            let data = []
                            if (res.data) {
                                this.connectionDbNums[item.data.id] = res.data.length

                                for (let i = 0; i < res.data.length; i++) {
                                    data.push({
                                        title: 'DB' + i + ' (' + res.data[i] + ')',
                                        db: i,  // dbindex
                                        count: res.data[i],
                                        selected: false,
                                        redis_id: item.data.id, // 继续redis_id
                                        action: 'select_db',
                                        render: (h, { root, node, data }) => {
                                            return h('span', { class: 'node-row' }, [
                                                h('span', { class: 'node-label' }, [
                                                    h('Icon', { props: { type: 'md-albums' } }),
                                                    h('span', {
                                                        attrs: { title: data.title },
                                                        on: { click: () => this.clickEvent(node) }
                                                    }, data.title)
                                                ]),
                                                h('span', { class: 'node-actions' }, [
                                                    h('Button', {
                                                        attrs: { title: '添加新数据' },
                                                        props: Object.assign({}, this.buttonProps, { icon: 'md-add' }),
                                                        on: {
                                                            click: () => {
                                                                this.newValue.db = data.db
                                                                this.newValue.redis_id = data.redis_id
                                                                this.newValue.key = ''
                                                                this.newValue.keyorscore = ''
                                                                this.newValue.data = ''
                                                                this.addKeyModal = true
                                                                this.currentHandleNodeData = { root, node, data }
                                                            }
                                                        }
                                                    }),
                                                    h('Button', {
                                                        attrs: { title: '清空数据库' },
                                                        class: 'danger',
                                                        props: Object.assign({}, this.buttonProps, { icon: 'md-trash' }),
                                                        on: {
                                                            click: () => {
                                                                this.confirmModalText = '是否要清空 "' + (this.currentConnection || '') + ' / DB(' + data.db + ')" 数据库? 该操作不可撤销。'
                                                                this.confirmModal = true
                                                                this.confirmModalEvent = () => {
                                                                    this.confirmModal = false
                                                                    Api.flushDB({
                                                                        id: data.redis_id,
                                                                        index: data.db
                                                                    }, (res) => {
                                                                        if (res.status !== 200) {
                                                                            this.$Message.error(res.msg)
                                                                            return
                                                                        }
                                                                        this.currentConnectionId = data.redis_id
                                                                        this.currentDbIndex = data.db
                                                                        this.clearAll(data)
                                                                        this.clearCurrentTabs()
                                                                        this.keysList = []
                                                                        this.currentTotalKeyNum = 0
                                                                        this.keyCursor = '0'
                                                                        this.$Message.success(res.msg)
                                                                    })
                                                                }
                                                            }
                                                        }
                                                    })
                                                ])
                                            ])
                                        }
                                    })
                                }
                            }
                            callback(data)
                        }
                    })

                    break
                case 'select_db':
                    Api.connectionServer({
                        id: item.redis_id,
                        index: item.db,
                        action: item.action,
                        filter: this.keyFilter
                    }, (res) => {
                        if (!res || res.status !== 200) {
                            this.abortLoad(item, callback, (res && res.msg) || '读取数据库失败')
                            return
                        }
                        item.loading = false
                        this.currentDbIndex = item.db
                        this.currentConnectionId = item.redis_id
                        if (!this.tabs.hasOwnProperty(this.getTabsKey())) {
                            this.$set(this.tabs, this.getTabsKey(), { keys: {} })
                        }
                        this.updateDbNodeTitle(item, res.data.length)
                        let data = []
                        // res.data = Array.from(new Set(res.data))
                        for (let i in res.data) {
                            let children = []
                            if (res.data[i].length > 1 || res.data[i][0] !== i) {
                                for (let y = 0; y < res.data[i].length; y++) {
                                    children.push({
                                        title: res.data[i][y],
                                        group: i,
                                        index: item.db,
                                        redis_id: item.redis_id,
                                        render: this.keyRenderFunc,
                                        action: 'get_value'
                                    })
                                }
                            }
                            let v = {
                                title: i,
                                redis_id: item.redis_id,
                                action: 'get_value',
                                index: item.db
                            }
                            if (children.length > 0) {
                                v.children = children
                                v.action = 'group'
                            } else {
                                v.render = this.keyRenderFunc
                            }
                            data.push(v)
                        }
                        callback(data)
                    })
                    break
            }
        },
        refreshEditors() {
            ['stringCodeMirror', 'otherCodeMirror'].forEach((name) => {
                const refs = this.$refs[name]
                if (!refs) return
                ;(Array.isArray(refs) ? refs : [refs]).forEach((instance) => {
                    if (instance && instance.codemirror) instance.codemirror.refresh()
                })
            })
        },
        keyRenderFunc(h, { root, node, data }) {
            return h('span', { class: 'node-row' }, [
                h('span', {
                    class: 'node-label',
                    on: {
                        click: () => {
                            this.cliOpen = false
                            this.selectChange([data])
                        }
                    }
                }, [
                    h('Icon', { props: { type: 'md-key' } }),
                    h('span', { attrs: { title: data.title } }, this.smllKey(data.title))
                ]),
                h('span', { class: 'node-actions' }, [
                    h('Button', {
                        attrs: { title: '删除键' },
                        class: 'danger',
                        props: Object.assign({}, this.buttonProps, { icon: 'md-close' }),
                        on: {
                            click: () => {
                                this.removeKey(data.title, () => {
                                    this.remove(root, node, data)
                                    this.updateDbKeyCount('sub')
                                    this.confirmModal = false
                                })
                            }
                        }
                    })
                ])
            ])
        }
    },
    beforeDestroy() {
        if (this.pubsubReconnectTimer) {
            window.clearTimeout(this.pubsubReconnectTimer)
            this.pubsubReconnectTimer = null
        }
        if (window.$websocket) {
            // 组件销毁后不要再触发重连
            window.$websocket.onclose = null
        }
    },
    watch: {
        // tab 切换后 CodeMirror 需要重新测量, 否则宽高还是隐藏时的旧值;
        // 检索词是按 key 独立的, 切 key 时清掉, 否则新 key 一打开就是"空列表"
        currentKey(newKey, oldKey) {
            if (newKey !== oldKey) {
                this.searchKey = ''
                this.currentSelectRowData = {}
            }
            this.$nextTick(this.refreshEditors)
        },
        // 切换连接/DB 时重置左侧 key 列表与选中态, 避免残留上一个库的数据
        getTabsKey(newVal, oldVal) {
            if (newVal !== oldVal) {
                this.activeKeyIndex = -1
                this.currentKey = ''
            }
        },
        currentConnectionId() {
            // 换了连接就要在新连接上重新订阅, 否则频道消息会串到上一个连接
            if (this.pubsubSubscribedId !== this.currentConnectionId) {
                this.pubsubSubscribedId = ''
                if (this.currentConnectionId !== '') this.$nextTick(this.ensurePubSubSubscribed)
            }
            if (this.$refs.infoTabs) {
                this.$nextTick(() => {
                    if (this.$refs.infoTabs) {
                        this.$refs.infoTabs.$forceUpdate()
                    }
                })
            }
            this.clearTerminal()
        },
        currentDbIndex() {
            this.clearTerminal()
        }
    }
}
</script>

