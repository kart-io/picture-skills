package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
)

const defaultAPI = "http://localhost:18090/v1"

// 退出码
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
	exitAuth  = 3
)

// spec 描述一个表驱动命令。Path 中的 {1}、{2} 是命令后的位置参数。
type spec struct {
	Method, Path string
	Pos          int    // 需要的位置参数个数
	Rev          bool   // 自动用绘本 revision（位置参数 1 为绘本 ID）作为 If-Match
	Confirm      bool   // 需要 --yes
	Help         string // help 输出
}

var commands = map[string]spec{
	"stories list":      {"GET", "/admin/stories", 0, false, false, "列表（--q --status --page --pageSize --all）"},
	"stories get":       {"GET", "/admin/stories/{1}", 1, false, false, "详情 ID"},
	"stories create":    {"POST", "/admin/stories", 0, false, false, "创建 --data/--set"},
	"stories update":    {"PATCH", "/admin/stories/{1}", 1, true, false, "更新 ID --data/--set（自动 If-Match）"},
	"stories delete":    {"DELETE", "/admin/stories/{1}", 1, true, true, "删除 ID --yes"},
	"stories validate":  {"POST", "/admin/stories/{1}/validate", 1, false, false, "发布前校验 ID"},
	"stories publish":   {"POST", "/admin/stories/{1}/publish", 1, true, false, "发布 ID"},
	"stories unpublish": {"POST", "/admin/stories/{1}/unpublish", 1, false, false, "下架 ID --set reason=…"},
	"stories preview":   {"GET", "/admin/stories/{1}/preview", 1, false, false, "预览 ID"},
	"stories import":    {Help: "从 JSON 导入绘本、素材并可发布：stories import 文件 [--force]"},
	"pages add":         {"POST", "/admin/stories/{1}/pages", 1, true, false, "添加页面 绘本ID --data/--set"},
	"pages update":      {"PATCH", "/admin/stories/{1}/pages/{2}", 2, true, false, "更新页面 绘本ID 页面ID"},
	"pages delete":      {"DELETE", "/admin/stories/{1}/pages/{2}", 2, true, true, "删除页面 绘本ID 页面ID --yes"},
	"pages reorder":     {"PUT", "/admin/stories/{1}/pages/order", 1, true, false, "页面排序 绘本ID --data"},
	"assets list":       {"GET", "/admin/assets", 0, false, false, "素材列表"},
	"assets upload":     {Help: "上传素材：assets upload 文件... [--type image|audio]"},
	"assets delete":     {"DELETE", "/admin/assets/{1}", 1, false, true, "删除素材 ID --yes"},
	"taxonomies list":   {"GET", "/admin/taxonomies", 0, false, false, "分类列表"},
	"taxonomies add":    {"POST", "/admin/taxonomies/{1}", 1, false, false, "新增 类型(styles|scenes|age-groups) --data"},
	"taxonomies update": {"PATCH", "/admin/taxonomies/{1}/{2}", 2, false, false, "更新 类型 code --data"},
	"featured get":      {"GET", "/admin/featured-stories", 0, false, false, "推荐位列表"},
	"featured set":      {"PUT", "/admin/featured-stories", 0, false, false, "设置推荐位 --data"},
	"characters list":   {"GET", "/admin/characters", 0, false, false, "汉字列表"},
	"characters add":    {"POST", "/admin/characters", 0, false, false, "新增汉字 --data"},
	"characters update": {"PATCH", "/admin/characters/{1}", 1, false, false, "更新汉字 ID --data"},
	"users list":        {"GET", "/admin/users", 0, false, false, "用户列表"},
	"users get":         {"GET", "/admin/users/{1}", 1, false, false, "用户详情 ID"},
	"users favorites":   {"GET", "/admin/users/{1}/favorites", 1, false, false, "用户收藏 ID"},
	"users history":     {"GET", "/admin/users/{1}/reading-history", 1, false, false, "用户阅读历史 ID"},
	"users delete":      {"DELETE", "/admin/users/{1}", 1, false, true, "删除用户 ID --yes"},
	"feedback list":     {"GET", "/admin/feedback", 0, false, false, "反馈列表"},
	"feedback get":      {"GET", "/admin/feedback/{1}", 1, false, false, "反馈详情 ID"},
	"feedback update":   {"PATCH", "/admin/feedback/{1}", 1, false, false, "处理反馈 ID --data"},
	"stats overview":    {"GET", "/admin/statistics/overview", 0, false, false, "总览统计"},
	"stats stories":     {"GET", "/admin/statistics/stories", 0, false, false, "绘本统计"},
	"audit-logs list":   {"GET", "/admin/audit-logs", 0, false, false, "审计日志"},
	"operators list":    {"GET", "/admin/operators", 0, false, false, "操作员列表"},
	"operators create":  {"POST", "/admin/operators", 0, false, false, "创建操作员 --data"},
	"operators update":  {"PATCH", "/admin/operators/{1}", 1, false, false, "更新操作员 ID --data"},
	"config get":        {"GET", "/admin/app-config/{1}", 1, false, false, "读配置 tab-bar|home-layout|learning-layout|profile-layout"},
	"config set":        {"PUT", "/admin/app-config/{1}", 1, false, false, "写配置 名称 --data"},
}

var boolFlags = map[string]bool{"all": true, "yes": true, "force": true, "password-stdin": true}
var globalValueFlags = map[string]bool{"api": true, "data": true, "set": true, "if-match": true, "type": true, "account": true}

type parsed struct {
	pos   []string
	flags map[string][]string
}

func (p parsed) get(k string) string {
	if v := p.flags[k]; len(v) > 0 {
		return v[len(v)-1]
	}
	return ""
}

func parseArgs(args []string) (parsed, error) {
	p := parsed{flags: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-" || !strings.HasPrefix(a, "--") {
			p.pos = append(p.pos, a)
			continue
		}
		k, v, hasV := strings.Cut(a[2:], "=")
		if boolFlags[k] {
			p.flags[k] = append(p.flags[k], "true")
			continue
		}
		if !hasV {
			if i+1 >= len(args) {
				return p, fmt.Errorf("参数 --%s 缺少值", k)
			}
			i++
			v = args[i]
		}
		p.flags[k] = append(p.flags[k], v)
	}
	return p, nil
}

type app struct {
	c      *Client
	p      parsed
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

// Run 是命令行入口，返回进程退出码。
func Run(args []string, env func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	p, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitUsage
	}
	if len(p.pos) == 0 || p.pos[0] == "help" {
		printHelp(stdout)
		return exitOK
	}
	base := firstNonEmpty(p.get("api"), env("PBCLI_API"), defaultAPI)
	path := env("PBCLI_SESSION_FILE")
	if path == "" {
		path = DefaultSessionPath()
	}
	a := &app{
		c: &Client{Base: strings.TrimRight(base, "/"), Store: &SessionStore{Path: path}, Account: env("PBCLI_ACCOUNT"), Password: env("PBCLI_PASSWORD"), Token: env("PBCLI_TOKEN")},
		p: p, stdin: stdin, stdout: stdout, stderr: stderr,
	}
	if env("PBCLI_ACCOUNT") == "" && p.get("account") != "" {
		a.c.Account = p.get("account")
	}
	code := a.dispatch()
	return code
}

func (a *app) dispatch() int {
	pos := a.p.pos
	switch pos[0] {
	case "login":
		return a.fail(a.login())
	case "logout":
		return a.fail(a.logout())
	case "whoami":
		return a.fail(a.request("GET", "/admin/auth/me", nil, nil, ""))
	case "api":
		if len(pos) < 3 {
			return a.usage("用法: pbcli api METHOD /admin/路径 [--data …]")
		}
		body, err := a.body()
		if err != nil {
			return a.usage(err.Error())
		}
		return a.fail(a.requestQ(strings.ToUpper(pos[1]), pos[2], a.queryFlags(), body, a.p.get("if-match")))
	}
	if len(pos) < 2 {
		return a.usage("缺少动作，运行 pbcli help 查看命令")
	}
	key := pos[0] + " " + pos[1]
	s, ok := commands[key]
	if !ok {
		return a.usage("未知命令: " + key)
	}
	rest := pos[2:]
	switch key {
	case "stories import":
		return a.fail(a.importStory(rest))
	case "assets upload":
		return a.fail(a.uploadAssets(rest))
	}
	if len(rest) < s.Pos {
		return a.usage(fmt.Sprintf("%s 需要 %d 个位置参数: %s", key, s.Pos, s.Help))
	}
	if s.Confirm && a.p.get("yes") == "" {
		return a.usage(key + " 是删除操作，请加 --yes 确认")
	}
	path := s.Path
	for i := 1; i <= s.Pos; i++ {
		path = strings.ReplaceAll(path, "{"+strconv.Itoa(i)+"}", url.PathEscape(rest[i-1]))
	}
	var q url.Values
	if s.Method == "GET" {
		q = a.queryFlags()
	} else if extra := a.queryFlags(); len(extra) > 0 {
		return a.usage(key + " 不支持这些参数: " + strings.Join(keys(extra), ","))
	}
	body, err := a.body()
	if err != nil {
		return a.usage(err.Error())
	}
	match := a.p.get("if-match")
	if s.Rev && match == "" {
		rev, err := a.revision(rest[0])
		if err != nil {
			return a.fail(err)
		}
		match = rev
	}
	if body == nil && s.Method != "GET" && s.Method != "DELETE" {
		body = []byte("{}")
	}
	return a.fail(a.requestQ(s.Method, path, q, body, match))
}

func (a *app) usage(msg string) int {
	fmt.Fprintln(a.stderr, msg)
	return exitUsage
}

// fail 把错误映射成退出码；nil 为成功。
func (a *app) fail(err error) int {
	if err == nil {
		return exitOK
	}
	fmt.Fprintf(a.stderr, "错误（%s）: %v\n", a.c.Base, err)
	if ae, ok := err.(*APIError); ok && (ae.Status == 401 || ae.Status == 403) {
		return exitAuth
	}
	return exitFail
}

func (a *app) queryFlags() url.Values {
	q := url.Values{}
	for k, vs := range a.p.flags {
		if boolFlags[k] || globalValueFlags[k] {
			continue
		}
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	return q
}

func keys(q url.Values) []string {
	out := make([]string, 0, len(q))
	for k := range q {
		out = append(out, "--"+k)
	}
	sort.Strings(out)
	return out
}

// body 由 --data（JSON | @文件 | -）与若干 --set k=v 合成。
func (a *app) body() ([]byte, error) {
	data, sets := a.p.get("data"), a.p.flags["set"]
	if data == "" && len(sets) == 0 {
		return nil, nil
	}
	raw := []byte(data)
	switch {
	case data == "-":
		b, err := io.ReadAll(a.stdin)
		if err != nil {
			return nil, err
		}
		raw = b
	case strings.HasPrefix(data, "@"):
		b, err := os.ReadFile(data[1:])
		if err != nil {
			return nil, err
		}
		raw = b
	}
	if len(sets) == 0 {
		if !json.Valid(raw) {
			return nil, fmt.Errorf("--data 不是合法 JSON")
		}
		return bytes.TrimSpace(raw), nil
	}
	obj := map[string]any{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("--data 与 --set 合用时必须是 JSON 对象: %w", err)
		}
	}
	for _, kv := range sets {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("--set 需要 key=value: %q", kv)
		}
		var val any
		if json.Unmarshal([]byte(v), &val) != nil {
			val = v // 非 JSON 当作字符串
		}
		obj[k] = val
	}
	return json.Marshal(obj)
}

func (a *app) revision(storyID string) (string, error) {
	res, err := a.c.Do("GET", "/admin/stories/"+url.PathEscape(storyID), nil, nil, "", nil)
	if err != nil {
		return "", err
	}
	var s struct {
		Revision int `json:"revision"`
	}
	if err := json.Unmarshal(res.Data, &s); err != nil || s.Revision == 0 {
		return "", fmt.Errorf("无法读取绘本 %s 的 revision", storyID)
	}
	return strconv.Itoa(s.Revision), nil
}

func (a *app) request(method, path string, q url.Values, body []byte, match string) error {
	return a.requestQ(method, path, q, body, match)
}

func (a *app) requestQ(method, path string, q url.Values, body []byte, match string) error {
	hdr := map[string]string{}
	if match != "" {
		hdr["If-Match"] = match
	}
	if a.p.get("all") != "" && method == "GET" {
		return a.getAll(path, q)
	}
	res, err := a.c.Do(method, path, q, body, "", hdr)
	if err != nil {
		return err
	}
	if res.Pagination != nil {
		fmt.Fprintf(a.stderr, "第 %d/%d 页，共 %d 条（--all 获取全部）\n", res.Pagination.Page, res.Pagination.TotalPages, res.Pagination.Total)
	}
	a.print(res.Data)
	return nil
}

func (a *app) getAll(path string, q url.Values) error {
	if q == nil {
		q = url.Values{}
	}
	var all []json.RawMessage
	for page := 1; ; page++ {
		q.Set("page", strconv.Itoa(page))
		res, err := a.c.Do("GET", path, q, nil, "", nil)
		if err != nil {
			return err
		}
		var items []json.RawMessage
		if err := json.Unmarshal(res.Data, &items); err != nil {
			return fmt.Errorf("--all 只能用于列表接口")
		}
		all = append(all, items...)
		if res.Pagination == nil || page >= res.Pagination.TotalPages || len(items) == 0 {
			break
		}
	}
	b, _ := json.Marshal(all)
	a.print(b)
	return nil
}

func (a *app) print(data json.RawMessage) {
	if len(data) == 0 || string(data) == "null" {
		return
	}
	var out bytes.Buffer
	if json.Indent(&out, data, "", "  ") != nil {
		out.Write(data)
	}
	fmt.Fprintln(a.stdout, out.String())
}

func (a *app) login() error {
	account := firstNonEmpty(a.p.get("account"), a.c.Account)
	password := a.c.Password
	if a.p.get("password-stdin") != "" {
		line, _ := bufio.NewReader(a.stdin).ReadString('\n')
		password = strings.TrimSpace(line)
	}
	if account == "" || password == "" {
		return fmt.Errorf("需要账号与密码：--account 或 PBCLI_ACCOUNT；密码用 PBCLI_PASSWORD 或 --password-stdin（不接受命令行明文密码）")
	}
	data, err := a.c.Login(account, password)
	if err != nil {
		return err
	}
	var d struct {
		User json.RawMessage `json:"user"`
	}
	_ = json.Unmarshal(data, &d)
	a.print(d.User)
	return nil
}

func (a *app) logout() error {
	a.c.loadSession()
	if a.c.session.AccessToken != "" && a.c.session.RefreshToken != "" {
		body, _ := json.Marshal(map[string]string{"refreshToken": a.c.session.RefreshToken})
		if _, err := a.c.send("POST", "/admin/auth/logout", nil, body, "application/json", nil, true); err != nil {
			fmt.Fprintf(a.stderr, "服务端登出失败（仍会删除本地令牌）: %v\n", err)
		}
	}
	return a.c.Store.Delete(a.c.Base)
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "pbcli — 运营后台命令行（只通过 /v1/admin 接口，权限与审计由服务端负责）")
	fmt.Fprintln(w, "\n用法: pbcli [--api URL] <分组> <动作> [参数] [--data JSON|@文件|-] [--set k=v]... [--if-match N] [--all] [--yes]")
	fmt.Fprintln(w, "环境变量: PBCLI_API PBCLI_ACCOUNT PBCLI_PASSWORD PBCLI_TOKEN PBCLI_SESSION_FILE")
	fmt.Fprintln(w, "退出码: 0 成功 / 1 失败 / 2 用法错误 / 3 未登录或无权限")
	fmt.Fprintln(w, "\n  login [--account A] [--password-stdin]   登录并缓存令牌")
	fmt.Fprintln(w, "  logout                                   登出并删除本地令牌")
	fmt.Fprintln(w, "  whoami                                   当前身份与权限")
	fmt.Fprintln(w, "  api METHOD /admin/路径 [--data …]         任意接口（覆盖所有有权限的操作）")
	names := make([]string, 0, len(commands))
	for k := range commands {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		fmt.Fprintf(w, "  %-18s %s\n", k, commands[k].Help)
	}
}
