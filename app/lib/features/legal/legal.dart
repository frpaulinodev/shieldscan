// ignore_for_file: deprecated_member_use
// Pie de página y textos legales. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';

const legalNotice = 'Plantilla generada; revisar con un abogado antes de lanzar.';

class AppFooter extends StatelessWidget {
  const AppFooter({super.key});
  @override
  Widget build(BuildContext context) => Center(
        child: Column(children: [
          Wrap(spacing: Space.x4, alignment: WrapAlignment.center, children: [
            TextButton(onPressed: () => context.go('/legal/privacidad'), child: const Text('Privacidad')),
            TextButton(onPressed: () => context.go('/legal/terminos'), child: const Text('Términos')),
          ]),
          Text('© 2026 ShieldScan · by FR · FRPROGRAMITY',
              textAlign: TextAlign.center, style: Theme.of(context).textTheme.bodySmall),
        ]),
      );
}

/// Pantalla de un documento legal (`privacidad` o `terminos`).
class LegalPage extends StatelessWidget {
  const LegalPage({super.key, required this.doc});
  final String doc;

  @override
  Widget build(BuildContext context) {
    final isPrivacy = doc == 'privacidad';
    return AppShell(
      title: isPrivacy ? 'Política de privacidad' : 'Términos de uso',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(legalNotice, style: const TextStyle(fontStyle: FontStyle.italic)),
        const SizedBox(height: Space.x4),
        SelectableText(isPrivacy ? privacy : terms, style: Theme.of(context).textTheme.bodyLarge),
      ]),
    );
  }
}

const privacy = 'ShieldScan solo analiza información pública de los sitios web (cabeceras HTTP y certificado). '
    'No guardamos las URLs escaneadas ni datos personales. La dirección IP se usa de forma temporal '
    'para aplicar el límite diario gratuito y se borra cada 24 horas. No vendemos ni compartimos datos.';
const terms = 'Solo escanea sitios que te pertenecen o que tienes permiso para analizar. ShieldScan hace '
    'revisiones pasivas y no ataca ni explota vulnerabilidades. Los resultados son orientativos y no '
    'sustituyen una auditoría profesional. Servicio ofrecido "tal cual" por FRPROGRAMITY.';
