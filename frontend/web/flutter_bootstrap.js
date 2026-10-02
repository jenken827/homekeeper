{{flutter_js}}
{{flutter_build_config}}

// 引擎默认从 https://fonts.gstatic.com/s/ 下载字体（启动时的 Roboto + 中文/emoji
// 的 Noto 分片），国内访问不了会让文字渲染一直等（表现为界面卡住）。
// 注意：index.html 里的 window.flutterConfiguration 在当前 Flutter 版本(3.38.x)
// 已废弃且会被 initializeEngine 的配置覆盖，必须像下面这样通过 load({config}) 传入。
// 镜像文件在 web/font-fallback/，可用 `bash dev.sh web-fonts` 重新同步。
_flutter.loader.load({
  config: {
    fontFallbackBaseUrl: "font-fallback/",
  },
  serviceWorkerSettings: {
    serviceWorkerVersion: {{flutter_service_worker_version}}
  }
});
