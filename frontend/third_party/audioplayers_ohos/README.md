# audioplayers_ohos（本地补丁副本）

来自 OpenHarmony 版 `audioplayers` 的 `audioplayers_ohos 5.2.1`，只保留构建所需的包元数据和 `ohos/` 源码。

上游的全局方法通道在处理 `init`、`setAudioContext`、`emitLog`、`emitError` 后没有调用
`MethodResult.success()`，Dart 侧 `AudioPlayer` 的全局初始化会一直等待，导致播放按钮永久停在加载中。
本副本在全局方法通道处理完已支持的方法后补上 `success(1)`；同时不再推送
`audio.onCurrentPosition`，因为当前 7.1.x 的 Dart 平台接口不解析该事件，位置由 Dart 侧
轮询 `getCurrentPosition`。其余内容不变。
