// ignore_for_file: deprecated_member_use
// Marco común de todas las pantallas: cabecera, menú, ancho máx. 1100 y pie. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../features/legal/legal.dart';
import '../responsive.dart';
import '../theme/theme_controller.dart';
import '../theme/tokens.dart';

const _nav = [
  ('Inicio', '/', Icons.home_outlined),
  ('Precios', '/precios', Icons.sell_outlined),
  ('Panel', '/panel', Icons.dashboard_outlined),
  ('Cuenta', '/cuenta', Icons.person_outline),
];

class AppShell extends ConsumerWidget {
  const AppShell({super.key, required this.child, this.title});
  final Widget child;
  final String? title;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final mobile = isMobile(context);
    final dark = ref.watch(themeModeProvider) == ThemeMode.dark;
    final pad = mobile ? Space.x4 : Space.x8;
    return Scaffold(
      appBar: AppBar(
        backgroundColor: Colors.transparent,
        elevation: 0,
        scrolledUnderElevation: 0,
        titleSpacing: pad,
        title: InkWell(
          borderRadius: BorderRadius.circular(kRadius),
          onTap: () => context.go('/'),
          child: Semantics(
            label: 'ShieldScan, ir al inicio',
            excludeSemantics: true,
            child: Row(mainAxisSize: MainAxisSize.min, children: [
              Icon(Icons.shield_rounded, color: Theme.of(context).colorScheme.primary, size: 28),
              const SizedBox(width: Space.x2),
              Flexible(child: Text('ShieldScan', overflow: TextOverflow.ellipsis, style: Theme.of(context).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold))),
            ]),
          ),
        ),
        actions: [
          if (!mobile)
            for (final n in _nav) TextButton(onPressed: () => context.go(n.$2), child: Text(n.$1)),
          IconButton(
            tooltip: dark ? 'Cambiar a tema claro' : 'Cambiar a tema oscuro',
            icon: Icon(dark ? Icons.light_mode_outlined : Icons.dark_mode_outlined),
            onPressed: () => ref.read(themeModeProvider.notifier).toggle(),
          ),
          if (!mobile)
            Padding(
              padding: const EdgeInsets.only(left: Space.x2),
              child: FilledButton(onPressed: () => context.go('/acceso'), child: const Text('Acceder')),
            ),
          if (mobile)
            Builder(
              builder: (c) => IconButton(
                tooltip: 'Abrir menú',
                icon: const Icon(Icons.menu),
                onPressed: () => Scaffold.of(c).openEndDrawer(),
              ),
            ),
          SizedBox(width: mobile ? Space.x2 : pad),
        ],
      ),
      endDrawer: mobile
          ? Drawer(
              child: SafeArea(
                child: ListView(children: [
                  for (final n in _nav)
                    ListTile(
                      minVerticalPadding: Space.x3,
                      leading: Icon(n.$3),
                      title: Text(n.$1),
                      onTap: () {
                        Navigator.pop(context);
                        context.go(n.$2);
                      },
                    ),
                  ListTile(
                    minVerticalPadding: Space.x3,
                    leading: const Icon(Icons.login),
                    title: const Text('Acceder'),
                    onTap: () {
                      Navigator.pop(context);
                      context.go('/acceso');
                    },
                  ),
                ]),
              ),
            )
          : null,
      body: SingleChildScrollView(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: kMaxWidth),
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: pad),
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                if (title != null)
                  Padding(
                    padding: const EdgeInsets.only(top: Space.x4, bottom: Space.x4),
                    child: Semantics(
                      header: true,
                      child: Text(title!, style: Theme.of(context).textTheme.headlineMedium),
                    ),
                  ),
                child,
                const SizedBox(height: Space.x12),
                const AppFooter(),
                const SizedBox(height: Space.x6),
              ]),
            ),
          ),
        ),
      ),
    );
  }
}
