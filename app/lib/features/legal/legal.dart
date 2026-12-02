// ignore_for_file: deprecated_member_use
// Pie de página y textos legales. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';

class AppFooter extends StatelessWidget {
  const AppFooter({super.key});
  @override
  Widget build(BuildContext context) => Column(children: [
        Wrap(spacing: 16, alignment: WrapAlignment.center, children: [
          TextButton(onPressed: () => _legal(context, 'Política de privacidad', privacy), child: const Text('Privacidad')),
          TextButton(onPressed: () => _legal(context, 'Términos de uso', terms), child: const Text('Términos')),
        ]),
        const Text('© 2026 ShieldScan · by FR · FRPROGRAMITY', style: TextStyle(color: Colors.white54)),
      ]);

  void _legal(BuildContext c, String t, String body) => showDialog(
      context: c,
      builder: (_) => AlertDialog(title: Text(t), content: SingleChildScrollView(child: Text(body)),
          actions: [TextButton(onPressed: () => Navigator.pop(c), child: const Text('Cerrar'))]));
}

const privacy = 'ShieldScan solo analiza información pública de los sitios web (cabeceras HTTP y certificado). '
    'No guardamos las URLs escaneadas ni datos personales. La dirección IP se usa de forma temporal '
    'para aplicar el límite diario gratuito y se borra cada 24 horas. No vendemos ni compartimos datos.';
const terms = 'Solo escanea sitios que te pertenecen o que tienes permiso para analizar. ShieldScan hace '
    'revisiones pasivas y no ataca ni explota vulnerabilidades. Los resultados son orientativos y no '
    'sustituyen una auditoría profesional. Servicio ofrecido "tal cual" por FRPROGRAMITY.';
