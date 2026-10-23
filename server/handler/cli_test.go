package handler

import (
	"reflect"
	"testing"
)

func TestParseCLIArgs(t *testing.T) {
	cases := []struct {
		in       string
		want     []string
		complete bool
	}{
		{"SET k v", []string{"SET", "k", "v"}, true},
		{`SET k "a b"`, []string{"SET", "k", "a b"}, true},
		{"SET k 'a b'", []string{"SET", "k", "a b"}, true},
		// 中文输入法敲出来的全角空格
		{"SET\u3000k\u3000v", []string{"SET", "k", "v"}, true},
		{"SET k \"\"", []string{"SET", "k", ""}, true},
		{`SET k a\ b`, []string{"SET", "k", "a b"}, true},
		{"CONFIG   GET  maxmemory", []string{"CONFIG", "GET", "maxmemory"}, true},
		{`SET k "say \"hi\""`, []string{"SET", "k", `say "hi"`}, true},
		{`SET k "a\nb"`, []string{"SET", "k", "a\nb"}, true},
		{"   ", nil, true},
		// 引号未闭合: 调用方要能提示, 而不是把残句发给 Redis
		{`SET k "unclosed`, []string{"SET", "k", "unclosed"}, false},
	}
	for _, c := range cases {
		got, complete := parseCLIArgs(c.in)
		if !reflect.DeepEqual(got, c.want) || complete != c.complete {
			t.Fatalf("parseCLIArgs(%q) = %q,%v want %q,%v", c.in, got, complete, c.want, c.complete)
		}
	}
}

func TestParseCommandPayload(t *testing.T) {
	// 新前端: JSON 数组
	name, args, err := parseCommandPayload([]interface{}{"SET", "k", float64(1)})
	if err != nil || name != "SET" || !reflect.DeepEqual(args, []interface{}{"k", "1"}) {
		t.Fatalf("array payload: %v %v %v", name, args, err)
	}
	// 前端把整行命令当成一个字符串提交时, 会先被 tokenizeAlwarys 拆成数组再 JSON 序列化
	name, args, err = parseCommandPayload(`[SET,num,2]`)
	if err != nil || name != "SET" || !reflect.DeepEqual(args, []interface{}{"num", "2"}) {
		t.Fatalf("bracket payload: %v %v %v", name, args, err)
	}
	// 老前端: 整行字符串
	name, args, err = parseCommandPayload(`SET k "a b"`)
	if err != nil || name != "SET" || !reflect.DeepEqual(args, []interface{}{"k", "a b"}) {
		t.Fatalf("string payload: %v %v %v", name, args, err)
	}
	// 空命令不应把 nil 传进 conn.Do
	if _, _, err = parseCommandPayload("   "); err == nil {
		t.Fatal("empty command should error")
	}
	if _, _, err = parseCommandPayload([]interface{}{}); err == nil {
		t.Fatal("empty array should error")
	}
}
