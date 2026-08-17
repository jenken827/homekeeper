import 'package:flutter/material.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:package_info_plus/package_info_plus.dart';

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

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return Scaffold(
      appBar: AppBar(title: Text(al.aboutTitle), centerTitle: true),
      body: ListView(
        children: [
          _buildAppHeader(),
          const SizedBox(height: 24),

          _buildSectionHeader(al.aboutVersionInfo),
          _buildInfoTile(
            icon: Icons.info_outline,
            title: al.aboutVersion,
            subtitle: _packageInfo?.version ?? al.loading,
          ),
          const Divider(height: 1),
          _buildInfoTile(
            icon: Icons.build_outlined,
            title: al.aboutBuildNumber,
            // 不直接显示 PackageInfo.buildNumber:--split-per-abi 会把它
            // override 为 abiIndex*1000+base(如 20262817),日期语义丢失。
            // 改为构建时由 dev.sh 注入真实日期 {{build-number}}。
            subtitle: '{{build-number}}-{{commit-hash}}',
          ),
          const SizedBox(height: 24),

          _buildSectionHeader(al.aboutAppInfo),
          _buildInfoTile(
            icon: Icons.description_outlined,
            title: al.aboutAppName,
            subtitle: _packageInfo?.appName ?? 'Money Tracker',
          ),
          const Divider(height: 1),
          _buildInfoTile(
            icon: Icons.inventory_2_outlined,
            title: al.aboutPackageName,
            subtitle: _packageInfo?.packageName ?? al.loading,
          ),
          const SizedBox(height: 24),

          _buildSectionHeader(al.aboutTechStack),
          _buildInfoTile(
            icon: Icons.phone_android,
            title: al.aboutFrontend,
            subtitle: 'Flutter',
          ),
          const Divider(height: 1),
          _buildInfoTile(
            icon: Icons.storage,
            title: al.aboutBackend,
            subtitle: 'Go + ConnectRPC',
          ),
          const Divider(height: 1),
          _buildInfoTile(icon: Icons.dataset, title: al.aboutDatabase, subtitle: 'SQLite'),
          const SizedBox(height: 24),

          _buildCopyright(),
        ],
      ),
    );
  }

  Widget _buildAppHeader() {
    final al = AppLocalizations.of(context)!;

    return Container(
      padding: const EdgeInsets.symmetric(vertical: 32),
      child: Column(
        children: [
          Container(
            width: 80,
            height: 80,
            decoration: BoxDecoration(
              color: Theme.of(context).colorScheme.primaryContainer,
              borderRadius: BorderRadius.circular(16),
            ),
            child: Icon(
              Icons.account_balance_wallet,
              size: 48,
              color: Theme.of(context).colorScheme.onPrimaryContainer,
            ),
          ),
          const SizedBox(height: 16),
          Text(
            _packageInfo?.appName ?? 'Money Tracker',
            style: Theme.of(
              context,
            ).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 4),
          Text(
            al.appName,
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildSectionHeader(String title) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 8),
      child: Text(
        title,
        style: Theme.of(context).textTheme.titleSmall?.copyWith(
          color: Theme.of(context).colorScheme.primary,
          fontWeight: FontWeight.bold,
        ),
      ),
    );
  }

  Widget _buildInfoTile({
    required IconData icon,
    required String title,
    required String subtitle,
  }) {
    return ListTile(
      leading: Icon(icon),
      title: Text(title),
      subtitle: Text(
        subtitle,
        style: Theme.of(context).textTheme.bodyMedium?.copyWith(
          color: Theme.of(context).colorScheme.onSurfaceVariant,
        ),
      ),
    );
  }

  Widget _buildCopyright() {
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        children: [
          Text(
            '© 2026 Money Tracker',
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}
