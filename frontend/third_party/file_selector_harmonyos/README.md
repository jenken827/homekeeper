# file_selector_harmonyos（本地补丁副本）

来自 pub.dev 的 `file_selector_harmonyos 1.1.0`，只保留 `lib/`、`ohos/` 和必需的包元数据。

上游把 `ohos/src/main/ets/plugin/FIleSelectorUtil.ets` 的首字母写成了大写 `I`，
而 `FileSelectorApiImpl.ets` 里按 `FileSelectorUtil` 引用。Linux 的大小写敏感文件系统上
Hvigor/Rollup 找不到模块，HAP 编译因此失败。本副本把文件名改为 `FileSelectorUtil.ets`，
其余内容不变。
