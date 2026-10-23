// CodeMirror 资源与选项: 只在入口加载一次, 组件各处共享同一份配置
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

export const editorOptions = {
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
}
