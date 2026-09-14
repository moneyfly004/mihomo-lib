//go:build !android && !darwin

package mihomelib

// applyTunDefaults 设置「外部 fd 模式」下的 tun 默认值 —— 其它平台（保守取值）。
//
// 走到这里说明被嵌入到了一个既非 Android 也非 darwin 的平台（例如 Linux 上做
// 集成测试）。保持与 Android 相同的保守设置：不自动改路由、不自动探测接口。
func applyTunDefaults(tun map[string]interface{}) {
	tun["auto-route"] = false
	tun["auto-detect-interface"] = false
}
