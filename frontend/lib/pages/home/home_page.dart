import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_skeleton/api/server_repository.dart';
import 'package:flutter_skeleton/blocs/blocs.dart';
import 'package:get_it/get_it.dart';

import '../../models/casdoor.dart';
import '../../router/router.dart';
import '../../services/casdoor_webview_login.dart';
import '../../services/desktop_oauth_service.dart';
import '../../services/local_storage.dart';
import '../../utils/utils.dart';

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  User? _user;

  @override
  void initState() {
    super.initState();
    _loadUser();
  }

  void _loadUser() {
    final ls = GetIt.I<LocalStorage>();
    setState(() {
      _user = ls.user;
    });
  }

  void _showAddDialog(BuildContext blocContext) {
    final nameController = TextEditingController();
    final emailController = TextEditingController();
    final formKey = GlobalKey<FormState>();

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
        ),
        title: const Text('添加 Demo'),
        content: Form(
          key: formKey,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextFormField(
                controller: nameController,
                decoration: InputDecoration(
                  labelText: '用户名',
                  prefixIcon: const Icon(Icons.person_outline),
                  border: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                  enabledBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                  focusedBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                ),
                validator: (v) =>
                    v == null || v.trim().isEmpty ? '请输入用户名' : null,
              ),
              const SizedBox(height: 16),
              TextFormField(
                controller: emailController,
                decoration: InputDecoration(
                  labelText: 'Email',
                  prefixIcon: const Icon(Icons.email_outlined),
                  border: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                  enabledBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                  focusedBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                ),
                keyboardType: TextInputType.emailAddress,
                validator: (v) =>
                    v == null || v.trim().isEmpty ? '请输入 Email' : null,
              ),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () {
              if (formKey.currentState!.validate()) {
                blocContext.read<DemoBloc>().add(
                      DemoAddEvent(
                        nameController.text.trim(),
                        emailController.text.trim(),
                      ),
                    );
                Navigator.pop(ctx);
              }
            },
            child: const Text('提交'),
          ),
        ],
      ),
    );
  }

  Future<void> _handleLogin() async {
    try {
      User? user;

      if (isDesktop()) {
        final oauthService = DesktopOAuthService();
        user = await oauthService.login();
        oauthService.dispose();
      } else if (isMobile()) {
        user = await showCasdoorWebViewLogin(context);
      }

      if (user != null && mounted) {
        _loadUser();
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('Login success: ${user.name}')));
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('Login error: $e')));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (ctx) => DemoBloc(context.read<ServerRepository>()),
      child: Builder(
        builder: (context) => Scaffold(
          appBar: AppBar(title: const Text('Home Page')),
          body: Center(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Text('Welcome to the Home Page!'),
                const SizedBox(height: 20),
                FilledButton(
                  onPressed: () => _showAddDialog(context),
                  child: const Text('Demo Add'),
                ),
                const SizedBox(height: 20),
                if (_user != null) ...[
                  Text('Logged in as: ${_user!.name}'),
                  const SizedBox(height: 20),
                ],
                FilledButton(
                  onPressed: _handleLogin,
                  child: Text(_user != null ? 'Re-login' : 'Login'),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
