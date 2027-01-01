import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/pages/legal/legal_document_page.dart';
import 'package:homekeeper/utils/legal_links.dart';
import 'package:package_info_plus/package_info_plus.dart';
import 'package:url_launcher/url_launcher.dart';

/// 构建标识（`<构建日期>-<短 commit>`），构建期由 `--dart-define=HOMEKEEPER_BUILD=...` 注入。
///
/// 不直接用 PackageInfo.buildNumber：`--split-per-abi` 会把它改写成
/// `abiIndex*1000+base`，日期语义丢失；源码里也不放占位符，没注入就整段不显示。
const _buildId = String.fromEnvironment('HOMEKEEPER_BUILD');

const _sourceCodeGitHubUrl = 'https://github.com/jenken827/homekeeper';
const _sourceCodeGitHubLabel = 'github.com/jenken827/homekeeper';
const _sourceCodeGitCodeUrl = 'https://gitcode.com/jenken827/homekeeper';
const _sourceCodeGitCodeLabel = 'gitcode.com/jenken827/homekeeper';

class AboutPage extends StatefulWidget {
  const AboutPage({super.key});

  @override
  State<AboutPage> createState() => _AboutPageState();
}

class _AboutPageState extends State<AboutPage> {
  PackageInfo? _packageInfo;

  @override
  void initState() {
    super.initState();
    _loadPackageInfo();
  }

  Future<void> _loadPackageInfo() async {
    final info = await PackageInfo.fromPlatform();
    if (mounted) {
      setState(() {
        _packageInfo = info;
      });
    }
  }

  /// 版本号；有构建标识时拼在后面，一处就能看出装的是哪次构建。
  String _versionLabel(AppLocalizations al) {
    final version = _packageInfo?.version ?? al.loading;
    return _buildId.isEmpty ? version : '$version ($_buildId)';
  }

  Future<void> _openSourceCode(String url) async {
    final al = AppLocalizations.of(context)!;
    var launched = false;
    try {
      launched = await launchUrl(
        Uri.parse(url),
        mode: kIsWeb
            ? LaunchMode.platformDefault
            : LaunchMode.externalApplication,
      );
    } catch (_) {
      // 统一按打开失败提示，避免把平台异常直接暴露给用户。
    }
    if (!mounted || launched) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(al.aboutOpenSourceFailed)));
  }

  Future<void> _openLegalDocument({
    required String title,
    required String assetPath,
  }) async {
    await openLegalDocument(context, title: title, assetPath: assetPath);
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return Scaffold(
      appBar: AppBar(title: Text(al.aboutTitle), centerTitle: true),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(16, 24, 16, 24),
        children: [
          _buildAppHeader(al),
          const SizedBox(height: 24),
          _buildIntroCard(al),
          const SizedBox(height: 24),
          _buildInfoCard(al),
          const SizedBox(height: 32),
          _buildCopyright(al),
        ],
      ),
    );
  }

  Widget _buildAppHeader(AppLocalizations al) {
    final theme = Theme.of(context);
    return Column(
      children: [
        Image.asset(
          'resources/icon/png/icon-512.png',
          width: 80,
          height: 80,
          fit: BoxFit.contain,
        ),
        const SizedBox(height: 12),
        Text(
          al.appName,
          style: theme.textTheme.headlineSmall?.copyWith(
            fontWeight: FontWeight.bold,
          ),
        ),
        const SizedBox(height: 4),
        Text(
          al.aboutSubtitle,
          style: theme.textTheme.bodyMedium?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
      ],
    );
  }

  Widget _buildIntroCard(AppLocalizations al) {
    final theme = Theme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(
                  Icons.auto_awesome_outlined,
                  size: 20,
                  color: theme.colorScheme.primary,
                ),
                const SizedBox(width: 8),
                Text(
                  al.aboutDescriptionTitle,
                  style: theme.textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Text(
              al.aboutDescription,
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
                height: 1.7,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildInfoCard(AppLocalizations al) {
    return Card(
      clipBehavior: Clip.antiAlias,
      child: Column(
        children: [
          _buildInfoTile(
            icon: Icons.info_outline,
            title: al.aboutVersion,
            subtitle: _versionLabel(al),
          ),
          const Divider(height: 1, indent: 56),
          _buildInfoTile(
            icon: Icons.code,
            title: al.aboutSourceGithub,
            subtitle: _sourceCodeGitHubLabel,
            onTap: () => _openSourceCode(_sourceCodeGitHubUrl),
          ),
          const Divider(height: 1, indent: 56),
          _buildInfoTile(
            icon: Icons.code,
            title: al.aboutSourceGitcode,
            subtitle: _sourceCodeGitCodeLabel,
            onTap: () => _openSourceCode(_sourceCodeGitCodeUrl),
          ),
          const Divider(height: 1, indent: 56),
          _buildInfoTile(
            icon: Icons.description_outlined,
            title: al.privacyUserAgreement,
            subtitle: al.privacyViewDocument,
            onTap: () => _openLegalDocument(
              title: al.privacyUserAgreement,
              assetPath: LegalLinks.userAgreementAsset,
            ),
          ),
          const Divider(height: 1, indent: 56),
          _buildInfoTile(
            icon: Icons.privacy_tip_outlined,
            title: al.privacyPolicy,
            subtitle: al.privacyViewDocument,
            onTap: () => _openLegalDocument(
              title: al.privacyPolicy,
              assetPath: LegalLinks.privacyPolicyAsset,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildInfoTile({
    required IconData icon,
    required String title,
    required String subtitle,
    VoidCallback? onTap,
  }) {
    final theme = Theme.of(context);
    final colorScheme = theme.colorScheme;
    final content = Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      child: Row(
        children: [
          Container(
            width: 36,
            height: 36,
            decoration: BoxDecoration(
              color: colorScheme.primaryContainer,
              borderRadius: BorderRadius.circular(8),
            ),
            child: Icon(icon, size: 18, color: colorScheme.onPrimaryContainer),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: theme.textTheme.bodyLarge?.copyWith(
                    fontWeight: FontWeight.w500,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  subtitle,
                  style: theme.textTheme.labelSmall?.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          if (onTap != null) ...[
            const SizedBox(width: 8),
            Icon(
              Icons.chevron_right,
              size: 20,
              color: colorScheme.onSurfaceVariant,
            ),
          ],
        ],
      ),
    );
    if (onTap == null) return content;
    return InkWell(onTap: onTap, child: content);
  }

  Widget _buildCopyright(AppLocalizations al) {
    final theme = Theme.of(context);
    return Center(
      child: Text(
        '© 2026 ${al.appName}',
        style: theme.textTheme.labelSmall?.copyWith(
          color: theme.colorScheme.onSurfaceVariant,
        ),
      ),
    );
  }
}
