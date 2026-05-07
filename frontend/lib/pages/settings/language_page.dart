import 'package:flutter/material.dart';
import 'package:get_it/get_it.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/services/services.dart';

class LanguagePage extends StatefulWidget {
  const LanguagePage({super.key});

  @override
  State<LanguagePage> createState() => _LanguagePageState();
}

class _LanguagePageState extends State<LanguagePage> {
  String _currentLanguageCode = '';
  final ls = GetIt.I.get<LocalStorage>();

  @override
  void initState() {
    super.initState();
    _currentLanguageCode = ls.themeLanguage.locale;
  }

  final List<LanguageOption> _languages = [
    LanguageOption.withFlagCodePoints(
      code: 'zh',
      name: '中文',
      flagCodePoints: [0x1F1E8, 0x1F1F3],
    ),
    LanguageOption.withFlagCodePoints(
      code: 'en',
      name: 'English',
      flagCodePoints: [0x1F1FA, 0x1F1F8],
    ),
  ];

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(title: Text(al.languageTitle)),
      body: Padding(
        padding: const EdgeInsets.all(16.0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(16.0),
              decoration: BoxDecoration(
                color: theme.colorScheme.surfaceContainerHighest.withAlpha(75),
                borderRadius: BorderRadius.circular(12.0),
                border: Border.all(
                  color: theme.colorScheme.outline.withAlpha(50),
                  width: 1.0,
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    al.languageCurrent,
                    style: theme.textTheme.labelMedium?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(height: 8),
                  Text(
                    _getCurrentLanguageName(_currentLanguageCode),
                    style: theme.textTheme.titleMedium?.copyWith(
                      color: theme.colorScheme.primary,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 24),
            Expanded(
              child: ListView.separated(
                itemCount: _languages.length,
                separatorBuilder: (context, index) => const SizedBox(height: 8),
                itemBuilder: (context, index) {
                  final language = _languages[index];
                  final isSelected = _currentLanguageCode == language.code;

                  return _LanguageTile(
                    language: language,
                    isSelected: isSelected,
                    onTap: () => _changeLanguage(language.code),
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }

  String _getCurrentLanguageName(String currentLocale) {
    final language = _languages.firstWhere(
      (lang) => lang.code == currentLocale,
      orElse: () => _languages.first,
    );
    return language.name;
  }

  void _changeLanguage(String languageCode) async {
    setState(() {
      _currentLanguageCode = languageCode;
    });
    ls.saveThemeLanguage(ls.themeLanguage.copyWith(locale: languageCode));
  }
}

class LanguageOption {
  final String code;
  final String name;
  final String flag;

  LanguageOption({required this.code, required this.name, required this.flag});

  factory LanguageOption.withFlagCodePoints({
    required String code,
    required String name,
    required List<int> flagCodePoints,
  }) {
    return LanguageOption(
      code: code,
      name: name,
      flag: String.fromCharCodes(flagCodePoints),
    );
  }
}

class _LanguageTile extends StatelessWidget {
  final LanguageOption language;
  final bool isSelected;
  final VoidCallback onTap;

  const _LanguageTile({
    required this.language,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Card(
      elevation: 0,
      color: isSelected
          ? theme.colorScheme.primaryContainer.withAlpha(75)
          : theme.colorScheme.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12.0),
        side: BorderSide(
          color: isSelected
              ? theme.colorScheme.primary
              : theme.colorScheme.outline.withAlpha(50),
          width: isSelected ? 2.0 : 1.0,
        ),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12.0),
        child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Row(
            children: [
              Container(
                width: 40,
                height: 40,
                decoration: BoxDecoration(
                  color: theme.colorScheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(20),
                ),
                child: Center(
                  child: Text(
                    language.flag,
                    style: const TextStyle(fontSize: 20),
                  ),
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      language.name,
                      style: theme.textTheme.titleMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                        color: isSelected
                            ? theme.colorScheme.primary
                            : theme.colorScheme.onSurface,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      language.code.toUpperCase(),
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ],
                ),
              ),
              if (isSelected)
                Icon(
                  Icons.check_circle,
                  color: theme.colorScheme.primary,
                  size: 24,
                ),
            ],
          ),
        ),
      ),
    );
  }
}
