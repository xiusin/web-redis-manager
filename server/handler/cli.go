package handler

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// legacyCommandArgs 兼容老版本前端: 那时前端提交的是 "SET key value" 这样的整串,
// 由后端自行拆分。
func legacyCommandArgs(raw string) []string {
	args, _ := parseCLIArgs(raw)
	return args
}

// parseCLIArgs 把一行命令行拆成参数列表, 语义对齐 redis-cli:
//   - 空白分隔, 支持双引号/单引号包裹带空格的参数
//   - 支持 \" \' \\ \n \r \t \xHH 转义
//   - 全角空格 / 不换行空格视同分隔符, 中文输入法敲出来的空格不再把参数粘成一坨
//
// 返回的 complete 表示引号是否正常闭合; 调用方可以据此提示而不是当成语法错误。
func parseCLIArgs(line string) (args []string, complete bool) {
	var (
		cur      strings.Builder
		hasToken bool
		quote    rune // 0 表示不在引号内
		escaped  bool
	)
	flush := func() {
		if hasToken {
			args = append(args, cur.String())
			cur.Reset()
			hasToken = false
		}
	}
	for i := 0; i < len(line); {
		r, size := utf8.DecodeRuneInString(line[i:])
		i += size
		if escaped {
			// 转义只在引号内和裸参数里都生效, redis-cli 的行为是一致的
			switch r {
			case 'n':
				cur.WriteByte('\n')
			case 'r':
				cur.WriteByte('\r')
			case 't':
				cur.WriteByte('\t')
			case 'b':
				cur.WriteByte('\b')
			case 'a':
				cur.WriteByte('\a')
			case 'x':
				if i+2 <= len(line) {
					cur.WriteString(decodeHex(line[i : i+2]))
					i += 2
					break
				}
				cur.WriteRune(r)
			default:
				cur.WriteRune(r)
			}
			hasToken = true
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
				hasToken = true
				continue
			}
			cur.WriteRune(r)
			hasToken = true
			continue
		}
		if r == '"' || r == '\'' {
			// 引号开启同时也意味着一个 token 开始了: SET k "" 的第三个参数是空串
			quote = r
			hasToken = true
			continue
		}
		if isCLISpace(r) {
			flush()
			continue
		}
		cur.WriteRune(r)
		hasToken = true
	}
	if escaped {
		// 行尾单独一个反斜杠, 当字面量处理, 别悄悄吞掉
		cur.WriteByte('\\')
		hasToken = true
	}
	flush()
	return args, quote == 0
}

func isCLISpace(r rune) bool {
	if unicode.IsSpace(r) {
		return true
	}
	switch r {
	case '\u3000', '\u00a0': // 全角空格、不换行空格
		return true
	}
	return false
}

func decodeHex(s string) string {
	n, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return "\\x" + s
	}
	return string(byte(n))
}

// toInterfaces 把字符串参数转成 conn.Do 需要的变参类型
func toInterfaces(args []string) []interface{} {
	ret := make([]interface{}, 0, len(args))
	for _, v := range args {
		ret = append(ret, v)
	}
	return ret
}

// decodeCommandArg 解出「一行命令」的原始文本。
// 前端一般会提交 JSON 数组(见 parseCommandPayload), 但 CLI 输入框直接敲的内容
// 会走表单提交, 拼出来的是 "[SET,num,1]" 这种形状: 先按 JSON 数组解, 解不开就当整行命令。
func decodeCommandArg(v interface{}) string {
	switch raw := v.(type) {
	case nil:
		return ""
	case string:
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			// 老前端是用 JSON.stringify 拼的, 里面全是裸词, Redis 本身就不可能收到这种命令:
			// 解不开 JSON 时按逗号切分, 拆出真正的参数(否则整串会被当成命令名发给服务端)
			arr, ok := splitBracketPayload(trimmed)
			if ok && len(arr) > 0 {
				parts := make([]string, 0, len(arr))
				for _, item := range arr {
					parts = append(parts, quoteForCLI(fmt.Sprintf("%v", item)))
				}
				return strings.Join(parts, " ")
			}
		}
		return raw
	default:
		return fmt.Sprintf("%v", raw)
	}
}

// splitBracketPayload 解析 "[SET,num,2]" / "[\"SET\",\"a b\"]" 两种形态
func splitBracketPayload(trimmed string) ([]interface{}, bool) {
	var arr []interface{}
	if err := json.Unmarshal([]byte(trimmed), &arr); err == nil {
		return arr, true
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(trimmed, "["), "]")
	if strings.TrimSpace(inner) == "" {
		return nil, false
	}
	raw := splitCommas(inner)
	if len(raw) == 0 {
		return nil, false
	}
	arr = make([]interface{}, 0, len(raw))
	for _, v := range raw {
		arr = append(arr, v)
	}
	return arr, true
}

// splitCommas 按顶层逗号切分(引号内的逗号不切)
func splitCommas(inner string) []string {
	var (
		out   []string
		cur   strings.Builder
		quote rune
	)
	for _, r := range inner {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			cur.WriteRune(r)
			continue
		}
		if r == '"' || r == '\'' {
			quote = r
			cur.WriteRune(r)
			continue
		}
		if r == ',' {
			out = append(out, unquote(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteRune(r)
	}
	out = append(out, unquote(cur.String()))
	return out
}

// unquote 去掉首尾包裹的引号
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// quoteForCLI 含空格/引号的参数重新加引号, 否则拼回去会被再次拆散
func quoteForCLI(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t\n\"'") {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
	}
	return s
}
