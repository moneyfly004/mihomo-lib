//go:build android

package mihomelib

// applyTunDefaults 设置「外部 fd 模式」下的 tun 默认值 —— Android 版本。
//
// Android：VpnService 已全量下发路由(0.0.0.0/0)与接口地址，且内核与 App 同进程、
// App 自身流量通过 addDisallowedApplication 排除在隧道外，因此内核**不需要**也
// **不应该**去 auto-route / 探测默认接口（非 root 下会失败或告警）。
func applyTunDefaults(tun map[string]interface{}) {
	tun["auto-route"] = false
	tun["auto-detect-interface"] = false
}
