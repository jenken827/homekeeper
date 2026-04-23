import 'package:flutter/material.dart';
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
    return Scaffold(
      appBar: AppBar(title: const Text('关于'), centerTitle: true),
      body: ListView(
        children: [
          _buildAppHeader(),
          const SizedBox(height: 24),

          // 版本信息
          _buildSectionHeader('版本信息'),
          _buildInfoTile(
            icon: Icons.info_outline,
            title: '版本号',
            subtitle: _packageInfo?.version ?? '加载中...',
          ),
          const Divider(height: 1),
          _buildInfoTile(
            icon: Icons.build_outlined,
            title: '构建号',
            subtitle: '${_packageInfo?.buildNumber}-{{commit-hash}}',
          ),
          const SizedBox(height: 24),

          // 应用信息
          _buildSectionHeader('应用信息'),
          _buildInfoTile(
            icon: Icons.description_outlined,
            title: '应用名称',
            subtitle: _packageInfo?.appName ?? 'Money Tracker',
          ),
          const Divider(height: 1),
          _buildInfoTile(
            icon: Icons.inventory_2_outlined,
            title: '包名',
            subtitle: _packageInfo?.packageName ?? '加载中...',
          ),
          const SizedBox(height: 24),

          // 技术信息
          _buildSectionHeader('技术栈'),
          _buildInfoTile(
            icon: Icons.phone_android,
            title: '前端框架',
            subtitle: 'Flutter',
          ),
          const Divider(height: 1),
          _buildInfoTile(
            icon: Icons.storage,
            title: '后端框架',
            subtitle: 'Go + ConnectRPC',
          ),
          const Divider(height: 1),
          _buildInfoTile(icon: Icons.dataset, title: '数据库', subtitle: 'SQLite'),
          const SizedBox(height: 24),

          // 版权信息
          _buildCopyright(),
        ],
      ),
    );
  }

  Widget _buildAppHeader() {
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
            '个人记账助手',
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
          const SizedBox(height: 4),
          Text(
            '轻松记账，掌控财务',
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}
