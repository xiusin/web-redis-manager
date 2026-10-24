package handler

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strconv"
)

// jsonNewDecoder 统一 json 解码入口: 输出到 interface{} 时保持数字为 float64,
// 这样 map[string]interface{} 里的 score / ttl 不需要在每个调用点重复处理类型。
func jsonNewDecoder(r *bytes.Reader) *json.Decoder {
	return json.NewDecoder(r)
}

func base64Std(raw []byte) string {
	return base64.StdEncoding.EncodeToString(raw)
}

func base64Decode(text string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(text)
}

// numberText 把数值字段转成字符串。
// 导出时 zset 分值刻意写成字符串(见 exportEntry), 但用户手改的导入文件里可能是数字,
// 这里两种都吃下: float64 用最短往返表示, 避免 1000000 变成 1e+06。
func numberText(v interface{}) string {
	switch n := v.(type) {
	case nil:
		return ""
	case json.Number:
		return n.String()
	case float64:
		return trimFloat(n)
	case float32:
		return trimFloat(float64(n))
	case string:
		return n
	default:
		return toString(v)
	}
}

func trimFloat(f float64) string {
	// 整数值不要带 .0
	if f == float64(int64(f)) {
		return strconvFormatInt(int64(f))
	}
	return strconvFormatFloat(f)
}

func strconvFormatInt(v int64) string {
	return strconv.FormatInt(v, 10)
}

func strconvFormatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// jsonMarshal 与 jsonNewDecoder 配对使用的编码入口
func jsonMarshal(v interface{}) (string, error) {
	raw, err := json.Marshal(v)
	return string(raw), err
}
