import 'dart:async';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/services/local_storage.dart';
import 'package:url_launcher/url_launcher.dart';

class PfmConnectPage extends StatefulWidget {
  const PfmConnectPage({super.key});

  @override
  State<PfmConnectPage> createState() => _PfmConnectPageState();
}

class _PfmConnectPageState extends State<PfmConnectPage> {
  final _baseUrlController = TextEditingController();
  final _prefixController = TextEditingController();
  final _ls = GetIt.I.get<LocalStorage>();

  bool _loading = false;
  bool _loaded = false;
  bool _connected = false;
  bool _pending = false;
  String? _connectUrl;
  String? _pfmUsername;
  String? _lastError;
  Timer? _pollTimer;

  @override
  void initState() {
    super.initState();
    _refreshStatus(initial: true);
  }

  @override
  void dispose() {
    _pollTimer?.cancel();
    _baseUrlController.dispose();
    _prefixController.dispose();
    super.dispose();
  }

  Future<void> _refreshStatus({bool initial = false}) async {
    if (!_ls.isConfigured) {
      if (mounted) setState(() => _loaded = true);
      return;
    }
    final res = await context.read<ServerRepository>().pfmBindingStatus();
    if (!mounted) return;
    if (!res.success || res.data == null) {
      if (initial) {
        setState(() {
          _loaded = true;
          _lastError = res.message;
        });
      }
      return;
    }
    final data = res.data!;
    setState(() {
      _loaded = true;
      _connected = data['connected'] == true;
      _pending = data['pending'] == true;
      _connectUrl = data['connect_url']?.toString();
      _pfmUsername = data['pfm_username']?.toString();
      final err = data['last_error']?.toString() ?? '';
      _lastError = err.isEmpty ? null : err;
      if (initial || _baseUrlController.text.trim().isEmpty) {
        final pendingUrl = data['pending_base_url']?.toString() ?? '';
        final activeUrl = data['base_url']?.toString() ?? '';
        _baseUrlController.text = pendingUrl.isNotEmpty
            ? pendingUrl
            : activeUrl;
        final pendingPrefix = data['pending_prefix']?.toString() ?? '';
        final activePrefix = data['prefix']?.toString() ?? '';
        _prefixController.text = pendingPrefix.isNotEmpty
            ? pendingPrefix
            : activePrefix;
      }
    });
    _syncPollTimer();
  }

  void _syncPollTimer() {
    if (_pending) {
      _pollTimer ??= Timer.periodic(const Duration(seconds: 2), (_) {
        _refreshStatus();
      });
    } else {
      _pollTimer?.cancel();
      _pollTimer = null;
    }
  }

  Future<void> _connect() async {
    if (_loading) return;
    final al = AppLocalizations.of(context)!;
    final baseUrl = _baseUrlController.text.trim();
    if (baseUrl.isEmpty) {
      _showMessage(al.pfmBaseUrl);
      return;
    }
    setState(() => _loading = true);
    try {
      final res = await context.read<ServerRepository>().pfmConnect(
        baseUrl: baseUrl,
        prefix: _prefixController.text.trim(),
      );
      if (!mounted) return;
      if (!res.success) {
        _showMessage(res.message ?? al.pfmConnectFailed);
        return;
      }
      final url = res.data?['connect_url']?.toString() ?? '';
      setState(() {
        _pending = true;
        _connectUrl = url;
        _lastError = null;
      });
      _syncPollTimer();
      if (url.isNotEmpty) {
        await _openAuthUrl(url);
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _openAuthUrl(String url) async {
    final al = AppLocalizations.of(context)!;
    final ok = await launchUrl(
      Uri.parse(url),
      mode: kIsWeb
          ? LaunchMode.platformDefault
          : LaunchMode.externalApplication,
    );
    if (!ok && mounted) {
      _showMessage(al.loginOidcOpenBrowserFailed);
    }
  }

  Future<void> _disconnect() async {
    final al = AppLocalizations.of(context)!;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.pfmDisconnectTitle),
        content: Text(al.pfmDisconnectMessage),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(al.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(al.pfmDisconnectButton),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    final res = await context.read<ServerRepository>().pfmDisconnect();
    if (!mounted) return;
    if (!res.success) {
      _showMessage(res.message ?? al.pfmConnectFailed);
      return;
    }
    _pollTimer?.cancel();
    _pollTimer = null;
    setState(() {
      _connected = false;
      _pending = false;
      _connectUrl = null;
      _pfmUsername = null;
      _lastError = null;
    });
  }

  void _showMessage(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(message)));
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final colorScheme = theme.colorScheme;
    return Scaffold(
      appBar: AppBar(title: Text(al.pfmConnectTitle)),
      body: !_loaded
          ? const Center(child: CircularProgressIndicator())
          : ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Card(
                  color: colorScheme.primaryContainer,
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Icon(
                          Icons.info_outline,
                          color: colorScheme.onPrimaryContainer,
                        ),
                        const SizedBox(width: 12),
                        Expanded(
                          child: Text(
                            al.pfmSameAuthentikHint,
                            style: theme.textTheme.bodyMedium?.copyWith(
                              color: colorScheme.onPrimaryContainer,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 16),
                Text(al.pfmConnectSubtitle, style: theme.textTheme.bodyMedium),
                const SizedBox(height: 16),
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: Row(
                      children: [
                        Icon(
                          _connected ? Icons.cloud_done : Icons.cloud_off,
                          color: _connected
                              ? Colors.green
                              : colorScheme.onSurfaceVariant,
                        ),
                        const SizedBox(width: 12),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                _connected
                                    ? al.pfmConnected
                                    : al.pfmNotConnected,
                                style: theme.textTheme.titleMedium,
                              ),
                              if (_connected && (_pfmUsername ?? '').isNotEmpty)
                                Text(
                                  _pfmUsername!,
                                  style: theme.textTheme.bodySmall,
                                ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 16),
                TextField(
                  controller: _baseUrlController,
                  enabled: !_loading,
                  keyboardType: TextInputType.url,
                  decoration: InputDecoration(
                    labelText: al.pfmBaseUrl,
                    hintText: al.pfmBaseUrlHint,
                    border: const OutlineInputBorder(),
                  ),
                ),
                const SizedBox(height: 16),
                TextField(
                  controller: _prefixController,
                  enabled: !_loading,
                  decoration: InputDecoration(
                    labelText: al.pfmPrefix,
                    hintText: al.pfmPrefixHint,
                    border: const OutlineInputBorder(),
                  ),
                ),
                if (_pending) ...[
                  const SizedBox(height: 16),
                  Card(
                    color: colorScheme.secondaryContainer,
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Text(
                            al.pfmPending,
                            style: theme.textTheme.bodyMedium?.copyWith(
                              color: colorScheme.onSecondaryContainer,
                            ),
                          ),
                          const SizedBox(height: 12),
                          if ((_connectUrl ?? '').isNotEmpty)
                            OutlinedButton.icon(
                              onPressed: () => _openAuthUrl(_connectUrl!),
                              icon: const Icon(Icons.open_in_browser),
                              label: Text(al.pfmOpenAuthPage),
                            ),
                        ],
                      ),
                    ),
                  ),
                ],
                if ((_lastError ?? '').isNotEmpty) ...[
                  const SizedBox(height: 16),
                  Text(
                    _lastError!,
                    style: theme.textTheme.bodyMedium?.copyWith(
                      color: colorScheme.error,
                    ),
                  ),
                ],
                const SizedBox(height: 24),
                FilledButton.icon(
                  onPressed: _loading ? null : _connect,
                  icon: _loading
                      ? const SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Icon(Icons.link),
                  label: Text(
                    _connected ? al.pfmReconnectButton : al.pfmConnectButton,
                  ),
                  style: FilledButton.styleFrom(
                    padding: const EdgeInsets.symmetric(vertical: 16),
                  ),
                ),
                if (_connected) ...[
                  const SizedBox(height: 12),
                  OutlinedButton.icon(
                    onPressed: _loading ? null : _disconnect,
                    icon: const Icon(Icons.link_off),
                    label: Text(al.pfmDisconnectButton),
                    style: OutlinedButton.styleFrom(
                      padding: const EdgeInsets.symmetric(vertical: 16),
                    ),
                  ),
                ],
                const SizedBox(height: 16),
                Text(
                  al.pfmCredentialsNote,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
    );
  }
}
