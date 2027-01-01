import 'dart:async';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/pages/legal/legal_document_page.dart';
import 'package:homekeeper/utils/legal_links.dart';
import 'package:homekeeper/widgets/privacy_consent_dialog.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../router/router.dart';
import '../../services/services.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({super.key});

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final _formKey = GlobalKey<FormState>();
  final _usernameController = TextEditingController();
  final _passwordController = TextEditingController();
  final _ls = GetIt.I.get<LocalStorage>();

  bool _isLoading = false;
  bool _obscurePassword = true;
  bool _authLoaded = false;
  bool _oidcEnabled = false;
  bool _localLoginEnabled = true;
  bool _privacyAccepted = false;
  bool _privacyDialogShowing = false;
  int _oidcPollGeneration = 0;

  @override
  void initState() {
    super.initState();
    _privacyAccepted = _ls.hasAcceptedPrivacyPolicy;
    if (_privacyAccepted) {
      _loadAuthConfig();
    } else {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) unawaited(_requestPrivacyConsent());
      });
    }
  }

  /// 首次启动或尚未同意时弹出隐私政策与用户协议。
  Future<void> _requestPrivacyConsent() async {
    if (_privacyAccepted || _privacyDialogShowing) return;
    _privacyDialogShowing = true;
    bool accepted = false;
    try {
      accepted = await showPrivacyConsentDialog(context);
    } finally {
      _privacyDialogShowing = false;
    }
    if (!mounted) return;
    if (!accepted) {
      // 用户暂不同意：仍展示登录页，但禁用登录入口并保留提示。
      setState(() => _authLoaded = true);
      return;
    }

    try {
      await _ls.acceptPrivacyPolicy();
    } catch (_) {
      if (!mounted) return;
      final al = AppLocalizations.of(context)!;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(al.privacySaveFailed)));
      return;
    }
    if (!mounted) return;
    setState(() => _privacyAccepted = true);
    await _loadAuthConfig();
  }

  Future<void> _loadAuthConfig() async {
    if (!_ls.isConfigured) {
      if (mounted) setState(() => _authLoaded = true);
      return;
    }
    final res = await context.read<ServerRepository>().authConfig();
    if (!mounted) return;
    setState(() {
      _authLoaded = true;
      if (res.success && res.data != null) {
        _oidcEnabled = res.data!['oidc_enabled'] == true;
        _localLoginEnabled = res.data!['local_login_enabled'] != false;
      } else {
        // 拿不到服务端能力时保留本地登录入口，后端的本地登录开关仍会兜底。
        _localLoginEnabled = true;
      }
    });
  }

  @override
  void dispose() {
    _oidcPollGeneration++;
    _usernameController.dispose();
    _passwordController.dispose();
    super.dispose();
  }

  Future<void> _handleLogin() async {
    if (!_privacyAccepted) {
      unawaited(_requestPrivacyConsent());
      return;
    }
    if (_isLoading) return;

    final al = AppLocalizations.of(context)!;
    if (!(_formKey.currentState?.validate() ?? false)) return;

    if (!_ls.isConfigured) {
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(al.loginServerRequired)));
      return;
    }

    setState(() => _isLoading = true);

    try {
      final res = await context.read<ServerRepository>().userLogin(
        username: _usernameController.text.trim(),
        password: _passwordController.text,
      );

      if (!mounted) return;
      if (!res.success) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(al.loginFailed(res.message ?? ''))),
        );
        return;
      }

      unawaited(GetIt.I<LocationTracker>().start());
      _navigateToHome();
    } finally {
      if (mounted) {
        setState(() => _isLoading = false);
      }
    }
  }

  Future<void> _handleOidcLogin() async {
    if (!_privacyAccepted) {
      unawaited(_requestPrivacyConsent());
      return;
    }
    if (_isLoading) return;
    final al = AppLocalizations.of(context)!;
    if (!_ls.isConfigured) {
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(al.loginServerRequired)));
      return;
    }
    final repo = context.read<ServerRepository>();
    final generation = ++_oidcPollGeneration;
    setState(() => _isLoading = true);
    try {
      final start = await repo.oidcStart();
      if (!mounted || generation != _oidcPollGeneration) return;
      if (!start.success) {
        _showError(start.message ?? al.loginFailed(''));
        return;
      }
      final authUrl = start.data?['auth_url']?.toString() ?? '';
      final loginId = start.data?['login_id']?.toString() ?? '';
      if (authUrl.isEmpty || loginId.isEmpty) {
        _showError(al.loginFailed('missing authorization URL'));
        return;
      }
      final launched = await launchUrl(
        Uri.parse(authUrl),
        mode: kIsWeb
            ? LaunchMode.platformDefault
            : LaunchMode.externalApplication,
      );
      if (!mounted || generation != _oidcPollGeneration) return;
      if (!launched) {
        _showError(al.loginOidcOpenBrowserFailed);
        return;
      }
      final deadline = DateTime.now().add(const Duration(minutes: 5));
      Map<String, dynamic>? result;
      while (mounted &&
          generation == _oidcPollGeneration &&
          DateTime.now().isBefore(deadline)) {
        await Future.delayed(const Duration(seconds: 1));
        if (!mounted || generation != _oidcPollGeneration) return;
        final poll = await repo.oidcPoll(loginId);
        if (!mounted || generation != _oidcPollGeneration) return;
        if (!poll.success) {
          if (poll.disconnected) continue;
          _showError(poll.message ?? al.loginFailed(''));
          return;
        }
        final status = poll.data?['status']?.toString() ?? '';
        if (status == 'pending') continue;
        if (status == 'ok') {
          result = poll.data;
          break;
        }
        if (status == 'not_found') {
          _showError(al.loginFailed('authorization request expired'));
          return;
        }
        _showError(poll.data?['error']?.toString() ?? al.loginFailed(''));
        return;
      }
      if (result == null) {
        _showError(al.loginOidcTimeout);
        return;
      }
      final token = result['token']?.toString() ?? '';
      final userId = int.tryParse(result['user_id']?.toString() ?? '') ?? 0;
      final username = result['username']?.toString() ?? '';
      final expiresAt =
          int.tryParse(result['expires_at']?.toString() ?? '') ?? 0;
      if (token.isEmpty || userId == 0) {
        _showError(al.loginFailed('invalid login response'));
        return;
      }
      await repo.saveOidcSession(
        token: token,
        expiresAt: expiresAt,
        userId: userId,
        username: username,
      );
      await repo.userProfile();
      if (!mounted) return;
      unawaited(GetIt.I<LocationTracker>().start());
      _navigateToHome();
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  void _showError(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message.isEmpty ? '登录失败' : message)));
  }

  void _navigateToHome() {
    const HomeRoute().go(context);
  }

  Future<void> _showServerConfigDialog() async {
    final al = AppLocalizations.of(context)!;
    final controller = TextEditingController(text: _ls.serverUrl ?? '');
    await showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        title: Text(al.serverConfigTitle),
        content: TextField(
          controller: controller,
          decoration: InputDecoration(
            hintText: al.serverConfigHint,
            prefixIcon: const Icon(Icons.link),
            border: OutlineInputBorder(borderRadius: BorderRadius.circular(12)),
            enabledBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(12),
            ),
            focusedBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(12),
            ),
          ),
          autofocus: true,
          keyboardType: TextInputType.url,
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          FilledButton(
            onPressed: () async {
              final url = controller.text.trim();
              if (url.isNotEmpty) {
                await _ls.saveServerUrl(url);
                if (ctx.mounted && mounted) {
                  context.read<ServerRepository>().setBaseUrl(url);
                  Navigator.pop(ctx);
                  if (_privacyAccepted) unawaited(_loadAuthConfig());
                  ScaffoldMessenger.of(
                    context,
                  ).showSnackBar(SnackBar(content: Text(al.serverConfigSaved)));
                  setState(() {});
                }
              }
            },
            child: Text(al.save),
          ),
        ],
      ),
    );
    setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final colorScheme = theme.colorScheme;
    final screenSize = MediaQuery.of(context).size;
    final isWideScreen = screenSize.width > 600;

    return Scaffold(
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: ConstrainedBox(
            constraints: BoxConstraints(
              maxWidth: isWideScreen ? 400 : double.infinity,
            ),
            child: Form(
              key: _formKey,
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Image.asset(
                    'resources/icon/png/icon-512.png',
                    width: 80,
                    height: 80,
                    fit: BoxFit.contain,
                    semanticLabel: al.appName,
                  ),
                  const SizedBox(height: 24),

                  Text(
                    al.loginWelcome,
                    style: theme.textTheme.headlineMedium?.copyWith(
                      fontWeight: FontWeight.bold,
                      color: colorScheme.onSurface,
                    ),
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: 8),

                  Text(
                    al.loginSubtitle,
                    style: theme.textTheme.bodyLarge?.copyWith(
                      color: colorScheme.onSurfaceVariant,
                    ),
                    textAlign: TextAlign.center,
                  ),
                  const SizedBox(height: 32),

                  if (!_authLoaded) ...[
                    const Center(child: CircularProgressIndicator()),
                  ] else ...[
                    if (_oidcEnabled) ...[
                      FilledButton.icon(
                        onPressed: _isLoading || !_privacyAccepted
                            ? null
                            : _handleOidcLogin,
                        icon: _isLoading
                            ? SizedBox(
                                width: 20,
                                height: 20,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: colorScheme.onPrimary,
                                ),
                              )
                            : const Icon(Icons.verified_user_outlined),
                        label: Text(
                          _isLoading ? al.loginOidcWaiting : al.loginOidcButton,
                        ),
                        style: FilledButton.styleFrom(
                          padding: const EdgeInsets.symmetric(vertical: 16),
                        ),
                      ),
                      if (_localLoginEnabled) ...[
                        const SizedBox(height: 16),
                        Row(
                          children: [
                            const Expanded(child: Divider()),
                            Padding(
                              padding: const EdgeInsets.symmetric(
                                horizontal: 12,
                              ),
                              child: Text(al.loginOr),
                            ),
                            const Expanded(child: Divider()),
                          ],
                        ),
                        const SizedBox(height: 16),
                      ],
                    ],
                    if (_localLoginEnabled) ...[
                      TextFormField(
                        controller: _usernameController,
                        enabled: !_isLoading && _privacyAccepted,
                        textInputAction: TextInputAction.next,
                        autocorrect: false,
                        decoration: InputDecoration(
                          labelText: al.loginUsername,
                          prefixIcon: const Icon(Icons.person_outline),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(12),
                          ),
                        ),
                        validator: (value) =>
                            (value == null || value.trim().isEmpty)
                            ? al.loginUsernameRequired
                            : null,
                      ),
                      const SizedBox(height: 16),
                      TextFormField(
                        controller: _passwordController,
                        enabled: !_isLoading && _privacyAccepted,
                        obscureText: _obscurePassword,
                        textInputAction: TextInputAction.done,
                        onFieldSubmitted: (_) => _handleLogin(),
                        decoration: InputDecoration(
                          labelText: al.loginPassword,
                          prefixIcon: const Icon(Icons.key_outlined),
                          suffixIcon: IconButton(
                            icon: Icon(
                              _obscurePassword
                                  ? Icons.visibility_off
                                  : Icons.visibility,
                            ),
                            onPressed: () => setState(
                              () => _obscurePassword = !_obscurePassword,
                            ),
                          ),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(12),
                          ),
                        ),
                        validator: (value) => (value == null || value.isEmpty)
                            ? al.loginPasswordRequired
                            : null,
                      ),
                      const SizedBox(height: 24),
                      FilledButton.icon(
                        onPressed: _isLoading || !_privacyAccepted
                            ? null
                            : _handleLogin,
                        icon: _isLoading
                            ? SizedBox(
                                width: 20,
                                height: 20,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: colorScheme.onPrimary,
                                ),
                              )
                            : const Icon(Icons.login),
                        label: Text(
                          _isLoading ? al.loginSigningIn : al.loginButton,
                        ),
                        style: FilledButton.styleFrom(
                          padding: const EdgeInsets.symmetric(vertical: 16),
                        ),
                      ),
                    ] else if (!_oidcEnabled) ...[
                      Text(
                        al.loginLocalDisabled,
                        textAlign: TextAlign.center,
                        style: theme.textTheme.bodyMedium?.copyWith(
                          color: colorScheme.error,
                        ),
                      ),
                    ],
                  ],
                  const SizedBox(height: 16),
                  if (!_privacyAccepted) ...[
                    _PrivacyRequiredCard(
                      onReview: () => unawaited(_requestPrivacyConsent()),
                    ),
                    const SizedBox(height: 12),
                  ],
                  const _PrivacyNotice(),
                  const SizedBox(height: 16),

                  OutlinedButton.icon(
                    onPressed: _isLoading ? null : _showServerConfigDialog,
                    icon: const Icon(Icons.dns),
                    label: Text(
                      al.loginServerLabel(
                        _ls.effectiveServerUrl ?? al.loginServerNotSet,
                      ),
                    ),
                    style: OutlinedButton.styleFrom(
                      padding: const EdgeInsets.symmetric(vertical: 16),
                    ),
                  ),

                  const SizedBox(height: 24),
                  Container(
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: colorScheme.surfaceContainerHighest,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: Row(
                      children: [
                        Icon(
                          Icons.info_outline,
                          size: 20,
                          color: colorScheme.onSurfaceVariant,
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            al.loginAccountHint,
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: colorScheme.onSurfaceVariant,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _PrivacyRequiredCard extends StatelessWidget {
  const _PrivacyRequiredCard({required this.onReview});

  final VoidCallback onReview;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final colorScheme = theme.colorScheme;
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: colorScheme.errorContainer,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Column(
        children: [
          Text(
            al.privacyRequiredHint,
            style: theme.textTheme.bodySmall?.copyWith(
              color: colorScheme.onErrorContainer,
            ),
            textAlign: TextAlign.center,
          ),
          const SizedBox(height: 4),
          TextButton(
            style: TextButton.styleFrom(
              foregroundColor: colorScheme.onErrorContainer,
            ),
            onPressed: onReview,
            child: Text(al.privacyReviewAction),
          ),
        ],
      ),
    );
  }
}

class _PrivacyNotice extends StatelessWidget {
  const _PrivacyNotice();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final colorScheme = theme.colorScheme;
    final style = theme.textTheme.bodySmall?.copyWith(
      color: colorScheme.onSurfaceVariant,
    );
    return Column(
      children: [
        Text(al.privacyNoticePrefix, style: style, textAlign: TextAlign.center),
        const SizedBox(height: 4),
        Wrap(
          alignment: WrapAlignment.center,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            _LegalLinkButton(
              label: al.privacyUserAgreement,
              assetPath: LegalLinks.userAgreementAsset,
            ),
            Text(al.privacyAnd, style: style),
            _LegalLinkButton(
              label: al.privacyPolicy,
              assetPath: LegalLinks.privacyPolicyAsset,
            ),
          ],
        ),
      ],
    );
  }
}

class _LegalLinkButton extends StatelessWidget {
  const _LegalLinkButton({required this.label, required this.assetPath});

  final String label;
  final String assetPath;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return TextButton(
      style: TextButton.styleFrom(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        minimumSize: const Size(0, 32),
        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
        visualDensity: VisualDensity.compact,
        textStyle: theme.textTheme.bodySmall?.copyWith(
          fontWeight: FontWeight.w600,
        ),
      ),
      onPressed: () =>
          openLegalDocument(context, title: label, assetPath: assetPath),
      child: Text(label),
    );
  }
}
