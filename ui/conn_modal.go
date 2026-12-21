package uiapp

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

var authModes = []string{es.AuthNone, es.AuthBasic, es.AuthAPIKey}

func authModeLabel(v string) string {
	switch v {
	case es.AuthBasic:
		return "Basic（用户名 / 密码）"
	case es.AuthAPIKey:
		return "API Key"
	default:
		return tr("无认证")
	}
}

// connEditor renders the create/edit connection dialog bound to editing.
// editing == nil means closed; a non-nil profile opens the dialog for it.
// The draft is preserved on backdrop click / Escape; only Cancel, Save or
// Save & Connect close it explicitly.
func connEditor(st *state.AppState, editing *ui.Signal[*es.Profile]) {
	allowClose := false
	ui.Watch(func() *es.Profile { return editing.Get() }, func(v, prev *es.Profile) {
		if v != nil {
			allowClose = false
			return
		}
		if prev != nil && !allowClose {
			editing.Set(prev)
		}
	})
	appDialogFor(editing, st, func(orig *es.Profile, panel ui.Element) {
		panel.Label(tr("连接配置"))
		panel.Style(s.Width(760), s.MaxWidth(860), s.Height(680), s.MaxHeight(780), s.Padding(0), s.Overflow(s.Clip))
		c := ui.Current()
		existing := false
		if _, ok := st.Profile(orig.ID); ok {
			existing = true
		}

		name := ui.NewSignal(orig.Name)
		urls := ui.NewSignal(orig.URLs)
		authMode := ui.NewSignal(orig.EffectiveAuthMode())
		username := ui.NewSignal(orig.Username)
		password := ui.NewSignal(orig.Password)
		apiKey := ui.NewSignal(orig.APIKey)
		tlsSkip := ui.NewSignal(orig.InsecureSkipVerify)
		timeoutStr := ui.NewSignal(strconv.Itoa(int(orig.EffectiveTimeout().Milliseconds())))
		env := ui.NewSignal(orig.EffectiveEnv())
		envColor := ui.NewSignal(es.NormalizeEnvColor(orig.EnvColor))
		readOnly := ui.NewSignal(orig.ReadOnly)

		testing := ui.NewSignal(false)
		testRan := ui.NewSignal(false)
		testOK := ui.NewSignal(false)
		testSummary := ui.NewSignal("")
		testSteps := ui.NewSignalFunc([]es.TestStep{}, slices.Equal)
		formErr := ui.NewSignal("")

		buildProfile := func() es.Profile {
			p := es.Profile{
				ID:                 orig.ID,
				Name:               strings.TrimSpace(name.Get()),
				URLs:               strings.TrimSpace(urls.Get()),
				AuthMode:           authMode.Get(),
				Username:           strings.TrimSpace(username.Get()),
				Password:           password.Get(),
				APIKey:             strings.TrimSpace(apiKey.Get()),
				InsecureSkipVerify: tlsSkip.Get(),
				TimeoutMs:          atoiDefault(timeoutStr.Get(), int(es.DefaultTimeout/time.Millisecond)),
				Folder:             orig.Folder,
				Env:                env.Get(),
				EnvColor:           envColor.Get(),
				ReadOnly:           readOnly.Get(),
			}
			rawNameEmpty := p.Name == ""
			p.Normalize()
			if rawNameEmpty {
				p.Name = ""
			}
			return p
		}

		validate := func(p es.Profile) []string {
			var problems []string
			if strings.TrimSpace(p.Name) == "" {
				problems = append(problems, tr("请填写连接名称"))
			}
			if strings.TrimSpace(p.URLs) == "" {
				// Normalize fills no address; Validate reports it below with
				// the standard message, so keep only the name problem here.
			}
			if problems2 := p.Validate(); len(problems2) > 0 {
				for _, pr := range problems2 {
					if pr == "请填写连接名称" {
						continue
					}
					problems = append(problems, pr)
				}
			}
			if t := atoiDefault(timeoutStr.Get(), -1); t <= 0 {
				problems = append(problems, tr("请求超时需为大于 0 的毫秒数"))
			}
			return problems
		}

		runTest := func() {
			p := buildProfile()
			if problems := validate(p); len(problems) > 0 {
				formErr.Set(strings.Join(problems, "；"))
				return
			}
			formErr.Set("")
			testing.Set(true)
			testRan.Set(false)
			testSummary.Set("")
			testSteps.Set([]es.TestStep{})
			snapshot := p
			state.RunAsync(c, 35*time.Second, func(ctx context.Context) (*es.TestResult, error) {
				return es.TestConnection(ctx, snapshot), nil
			}, func(res *es.TestResult, _ error) {
				testing.Set(false)
				testRan.Set(true)
				if res == nil {
					testOK.Set(false)
					testSummary.Set(tr("测试未返回结果"))
					return
				}
				testOK.Set(res.OK)
				testSteps.Set(res.Steps)
				if res.OK {
					testSummary.Set(res.Summary)
				} else {
					testSummary.Set(res.Error)
				}
			})
		}

		save := func(andConnect bool) {
			p := buildProfile()
			if problems := validate(p); len(problems) > 0 {
				formErr.Set(strings.Join(problems, "；"))
				return
			}
			formErr.Set("")
			p.Normalize()
			if !st.UpsertProfile(c, p) {
				return
			}
			allowClose = true
			editing.Set(nil)
			if andConnect {
				st.ConnectProfile(c, p.ID)
			}
		}

		ui.Column().Style(fillCol).Children(func() {
			// Header.
			ui.Column().Style(s.Padding(space4, space4, space2, space4), s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if existing {
						return tr("编辑连接")
					}
					return tr("新建连接")
				}).Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Text(tr("配置 Elasticsearch 节点地址、认证与 TLS 选项；用户名密码 / API Key 保存在独立的凭据文件中。")).Style(hintStyle)
			})

			ui.ScrollView().Style(s.Grow(1), s.Padding(space2, space4), s.Gap(space3)).Children(func() {
				// Basic info.
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("基础信息")).Style(s.FontSize(13), s.FontWeight(s.Bold))
					ui.Row().Style(s.Gap(space3)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(space1)).Children(func() {
							ui.Text(tr("连接名称 *")).Style(fieldLabelStyle)
							ui.TextInput(name).Placeholder(tr("例如 本地开发集群")).Label(tr("连接名称")).Style(s.Width(s.Fill))
						})
						ui.Column().Style(s.Width(160), s.Gap(space1)).Children(func() {
							ui.Text(tr("请求超时（毫秒）")).Style(fieldLabelStyle)
							ui.TextInput(timeoutStr).Placeholder("10000").Label(tr("请求超时（毫秒）")).Style(s.Width(s.Fill))
						})
					})
					field(tr("节点地址 *"), tr("支持多个地址，用逗号或换行分隔；未写协议时默认 http://，多个地址会自动故障转移。"), func() {
						ui.TextInput(urls).Placeholder("http://localhost:9200, http://node2:9200").Label(tr("节点地址")).Style(s.Width(s.Fill))
					})
				})

				// Authentication.
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("认证")).Style(s.FontSize(13), s.FontWeight(s.Bold))
					ui.SelectNamed(authMode, authModes, authModeLabel).Label(tr("认证方式")).Style(s.Width(260))
					ui.Dynamic(func() {
						switch authMode.Get() {
						case es.AuthBasic:
							ui.Row().Style(s.Gap(space3)).Children(func() {
								ui.Column().Style(s.Grow(1), s.Gap(space1)).Children(func() {
									ui.Text(tr("用户名")).Style(fieldLabelStyle)
									ui.TextInput(username).Placeholder("elastic").Label(tr("用户名")).Style(s.Width(s.Fill))
								})
								ui.Column().Style(s.Grow(1), s.Gap(space1)).Children(func() {
									ui.Text(tr("密码")).Style(fieldLabelStyle)
									ui.TextInput(password).Password(true).Label(tr("密码")).Style(s.Width(s.Fill))
								})
							})
						case es.AuthAPIKey:
							field(tr("API Key"), tr("支持 encoded API Key（Base64）或 id:api_key 形式，将作为 Authorization: ApiKey 头发送。"), func() {
								ui.TextInput(apiKey).Password(true).Label(tr("API Key")).Style(s.Width(s.Fill))
							})
						default:
							ui.Text(tr("不发送认证头；若集群开启了安全认证，请选择 Basic 或 API Key。")).Style(hintStyle)
						}
					})
					ui.Switch(tlsSkip, tr("跳过 TLS 证书校验（仅用于自签名 / 测试环境）"))
				})

				// Environment & safety.
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("环境与安全")).Style(s.FontSize(13), s.FontWeight(s.Bold))
					ui.Row().Style(s.Gap(space3)).Children(func() {
						ui.Column().Style(s.Gap(space1)).Children(func() {
							ui.Text(tr("环境标识")).Style(fieldLabelStyle)
							ui.SelectNamed(env, es.EnvOptions(), envLabel).Label(tr("环境标识")).Style(s.Width(160))
						})
						ui.Column().Style(s.Gap(space1)).Children(func() {
							ui.Text(tr("顶部警戒边框颜色")).Style(fieldLabelStyle)
							ui.SelectNamed(envColor, es.EnvColorOptions(), envColorLabel).Label(tr("顶部警戒边框颜色")).Style(s.Width(200))
						})
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
						ui.Switch(readOnly, tr("只读模式（拦截所有写操作）"))
						ui.Show(readOnly, func() { pill(tr("只读"), "warning") })
					})
					ui.Text(tr("环境标识用于展示与风险提示；顶部警戒边框会以醒目的颜色条显示在工作区顶部（默认生产红色、预发橙色、测试绿色）。只读模式会在界面与状态层同时拦截索引写入、删除、Force Merge、别名变更与任意请求中的写方法（PUT / DELETE）。")).Style(hintStyle, s.LineHeight(1.5))
				})

				// Test connection.
				ui.Column().Style(cardCol).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
						ui.Text(tr("测试连接")).Style(s.FontSize(13), s.FontWeight(s.Bold))
						ui.Text(tr("分步校验配置、节点握手（GET /）与集群健康（_cluster/health）")).Style(hintStyle)
						ui.Spacer()
						ui.Button(tr("测试连接")).Style(smallBtn).Disabled(testing).OnClick(runTest)
						ui.Show(testing, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
					})
					ui.Show(func() bool { return testRan.Get() && testSummary.Get() != "" }, func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
							ui.Dynamic(func() {
								if testing.Get() {
									return
								}
								if testOK.Get() {
									pill(tr("连接成功"), "success")
								} else {
									pill(tr("连接失败"), "danger")
								}
							})
							ui.Text(testSummary).Style(small, s.Grow(1))
						})
					})
					ui.Show(func() bool { return len(testSteps.Get()) > 0 }, func() {
						ui.Column().Style(s.Gap(space1)).Children(func() {
							ui.For(testSteps, func(st es.TestStep) string { return st.Name }, func(step es.TestStep) {
								ui.Row().Style(s.Align(s.Start), s.Gap(space2), s.Padding(3, 0)).Children(func() {
									if step.Status == "ok" {
										pill(tr("通过"), "success")
									} else {
										pill(tr("失败"), "danger")
									}
									ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
										ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
											ui.Text(step.Name).Style(small, s.FontWeight(s.Medium))
											ui.Textf("%d ms", step.DurationMs).Style(tiny, muted)
										})
										ui.Text(step.Detail).Style(tiny, muted, s.Wrap(true))
									})
								})
							})
						})
					})
				})
				errorBanner(func() string { return formErr.Get() })
			})

			// Footer.
			ui.Row().Style(
				s.Padding(space3, space4), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
				s.Justify(s.End), s.Gap(8), s.Align(s.Center),
			).Children(func() {
				ui.Button(tr("取消")).Style(smallBtn).OnClick(func() {
					allowClose = true
					editing.Set(nil)
				})
				ui.Button(tr("保存")).Style(smallBtn).OnClick(func() { save(false) })
				ui.PrimaryButton(tr("保存并连接")).Style(smallBtn).OnClick(func() { save(true) })
			})
		})
	})
}
