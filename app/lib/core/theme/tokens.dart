// ignore_for_file: deprecated_member_use
// Tokens del sistema de diseño. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';

/// Escala de espaciado de 4 px.
abstract final class Space {
  static const double x1 = 4, x2 = 8, x3 = 12, x4 = 16, x6 = 24, x8 = 32, x12 = 48;
}

const double kRadius = 14;
const double kMaxWidth = 1100;
const double kTouch = 48;

enum Severity { ok, low, medium, high }

Severity severityOf(Object? s) => switch (s) {
      'ok' => Severity.ok,
      'low' => Severity.low,
      'medium' => Severity.medium,
      _ => Severity.high,
    };

extension SeverityInfo on Severity {
  String get label => switch (this) {
        Severity.ok => 'OK',
        Severity.low => 'Bajo',
        Severity.medium => 'Medio',
        Severity.high => 'Alto',
      };
  IconData get icon => switch (this) {
        Severity.ok => Icons.check_circle,
        Severity.low => Icons.info,
        Severity.medium => Icons.warning_amber_rounded,
        Severity.high => Icons.error,
      };
}

/// Colores propios (severidad, glow) y estilo monoespaciado, accesibles con
/// `ShieldTokens.of(context)`.
class ShieldTokens extends ThemeExtension<ShieldTokens> {
  const ShieldTokens({
    required this.ok,
    required this.low,
    required this.medium,
    required this.high,
    required this.glow,
    required this.mono,
  });

  final Color ok, low, medium, high;
  final List<BoxShadow> glow;
  final TextStyle mono;

  static const dark = ShieldTokens(
    ok: Color(0xFF00E5A8),
    low: Color(0xFFFFC94D),
    medium: Color(0xFFFF8A3D),
    high: Color(0xFFFF4D6D),
    glow: [BoxShadow(color: Color(0x2200E5A8), blurRadius: 24, spreadRadius: 1)],
    mono: TextStyle(fontFamily: 'monospace', fontSize: 13),
  );
  static const light = ShieldTokens(
    ok: Color(0xFF00A37A),
    low: Color(0xFFC98A00),
    medium: Color(0xFFE06A12),
    high: Color(0xFFD92D4B),
    glow: [BoxShadow(color: Color(0x14141A2E), blurRadius: 16, offset: Offset(0, 4))],
    mono: TextStyle(fontFamily: 'monospace', fontSize: 13),
  );

  static ShieldTokens of(BuildContext context) => Theme.of(context).extension<ShieldTokens>() ?? dark;

  Color color(Severity s) => switch (s) {
        Severity.ok => ok,
        Severity.low => low,
        Severity.medium => medium,
        Severity.high => high,
      };

  ShieldTokens withMono(TextStyle m) => ShieldTokens(ok: ok, low: low, medium: medium, high: high, glow: glow, mono: m);

  @override
  ShieldTokens copyWith({TextStyle? mono}) => withMono(mono ?? this.mono);

  @override
  ShieldTokens lerp(ThemeExtension<ShieldTokens>? other, double t) =>
      t < 0.5 ? this : (other as ShieldTokens? ?? this);
}
