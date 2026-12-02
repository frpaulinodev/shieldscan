// Rutas de la app (go_router). by FR · FRPROGRAMITY
import 'package:go_router/go_router.dart';

import '../features/auth/auth_page.dart';
import '../features/billing/billing_page.dart';
import '../features/billing/plans.dart';
import '../features/history/dashboard_page.dart';
import '../features/legal/legal.dart';
import '../features/scan/result_page.dart';
import '../features/scan/scan_page.dart';

GoRouter buildRouter({String initial = '/'}) => GoRouter(initialLocation: initial, routes: [
      GoRoute(path: '/', builder: (_, __) => const ScanPage()),
      GoRoute(path: '/resultado', builder: (_, __) => const ResultPage()),
      GoRoute(path: '/acceso', builder: (_, __) => const AuthPage()),
      GoRoute(path: '/registro', builder: (_, __) => const AuthPage(register: true)),
      GoRoute(path: '/panel', builder: (_, __) => const DashboardPage()),
      GoRoute(path: '/precios', builder: (_, __) => const PricingPage()),
      GoRoute(path: '/cuenta', builder: (_, __) => const AccountPage()),
      GoRoute(path: '/facturacion', builder: (_, __) => const BillingPage()),
      GoRoute(path: '/legal/:doc', builder: (_, s) => LegalPage(doc: s.pathParameters['doc'] ?? 'terminos')),
    ]);
