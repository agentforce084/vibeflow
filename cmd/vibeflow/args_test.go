package main

import "testing"

func TestParseNew(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want newOpts
	}{
		{"只有标题", []string{"标题"}, newOpts{title: "标题", level: "medium", by: "unknown"}},
		{"指定档位与人", []string{"标题", "--level", "light", "--as", "张三"}, newOpts{title: "标题", level: "light", by: "张三"}},
		{"档位缺值", []string{"标题", "--level"}, newOpts{title: "标题", level: "medium", by: "unknown"}},
		{"选项在标题前", []string{"--as", "李四", "标题"}, newOpts{title: "标题", level: "medium", by: "李四"}},
		{"空参数", nil, newOpts{title: "", level: "medium", by: "unknown"}},
	}
	for _, c := range cases {
		if got := parseNew(c.args); got != c.want {
			t.Errorf("%s：期望 %+v，实际 %+v", c.name, c.want, got)
		}
	}
}

func TestParseInit(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want initOpts
	}{
		{"默认", nil, initOpts{root: ".", yes: false}},
		{"原地确认", []string{"--yes"}, initOpts{root: ".", yes: true}},
		{"短选项", []string{"-y"}, initOpts{root: ".", yes: true}},
		{"指定目录", []string{"/tmp/x", "--yes"}, initOpts{root: "/tmp/x", yes: true}},
		{"未知选项被忽略", []string{"--verbose"}, initOpts{root: ".", yes: false}},
	}
	for _, c := range cases {
		if got := parseInit(c.args); got != c.want {
			t.Errorf("%s：期望 %+v，实际 %+v", c.name, c.want, got)
		}
	}
}

func TestParseApprove(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want approveOpts
	}{
		{"齐全", []string{"dir", "--as", "张三"}, approveOpts{path: "dir", by: "张三"}},
		{"代批与空格路径", []string{"--delegated", "dir a", "--as", "张三"}, approveOpts{path: "dir a", by: "张三", delegated: true}},
		{"选项分隔两个路径", []string{"a", "--as", "张三", "b"}, approveOpts{}},
		{"缺人", []string{"dir"}, approveOpts{path: "dir", by: ""}},
		{"缺路径", []string{"--as", "张三"}, approveOpts{path: "", by: "张三"}},
		{"顺序颠倒", []string{"--as", "张三", "dir"}, approveOpts{path: "dir", by: "张三"}},
	}
	for _, c := range cases {
		if got := parseApprove(c.args); got != c.want {
			t.Errorf("%s：期望 %+v，实际 %+v", c.name, c.want, got)
		}
	}
}

func TestParseCheckArtifact(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want checkArtifactOpts
	}{
		{"路径包含空格", []string{"dir a", "--close"}, checkArtifactOpts{path: "dir a", close: true}},
		{"选项分隔两个路径", []string{"a", "--close", "b"}, checkArtifactOpts{}},
		{"只有路径", []string{"dir"}, checkArtifactOpts{path: "dir"}},
		{"收口", []string{"--close", "dir"}, checkArtifactOpts{path: "dir", close: true}},
		{"选项在后", []string{"dir", "--close"}, checkArtifactOpts{path: "dir", close: true}},
		{"空", nil, checkArtifactOpts{}},
	}
	for _, c := range cases {
		if got := parseCheckArtifact(c.args); got != c.want {
			t.Errorf("%s：期望 %+v，实际 %+v", c.name, c.want, got)
		}
	}
}

// 非法档位是用法错误（退出码 2），不是"有阻断"（1）——见 usage 里的退出码约定。
// 这个判定必须在进创建流程之前做，否则会被当成"创建失败"退 1。
func TestValidLevel(t *testing.T) {
	for _, ok := range []string{"light", "medium", "heavy"} {
		if !validLevel(ok) {
			t.Errorf("%q 应视为合法档位", ok)
		}
	}
	for _, bad := range []string{"", "tiny", "Light", "heavy ", "1"} {
		if validLevel(bad) {
			t.Errorf("%q 不应视为合法档位", bad)
		}
	}
}

func TestRejectAmbiguousPaths(t *testing.T) {
	for _, paths := range [][]string{
		{"a", "b"}, {"a", "b", "c"}, {".vibeflow/changes/CHG-*"},
		{"CHG-?"}, {"a", "--typo"}, {"--typo"}, {"", "b"},
	} {
		if got := parseApprove(append([]string{"--as", "审核人"}, paths...)); got.path != "" {
			t.Errorf("approve %q 意外选中 %q", paths, got.path)
		}
		if got := parseCheckArtifact(append([]string{"--close"}, paths...)); got.path != "" {
			t.Errorf("check-artifact %q 意外选中 %q", paths, got.path)
		}
	}
}
