// ignore_for_file: deprecated_member_use
// Componentes reutilizables: SurfaceCard, SeverityChip, ScoreGauge, EmptyState,
// CodeSnippet, RadarScan, PlanCard. by FR · FRPROGRAMITY
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../responsive.dart';
import '../theme/tokens.dart';

/// Tarjeta con superficie, borde y glow del color primario en modo oscuro.
class SurfaceCard extends StatelessWidget {
  const SurfaceCard({super.key, required this.child, this.padding = const EdgeInsets.all(Space.x4), this.highlight = false});
  final Widget child;
  final EdgeInsetsGeometry padding;
  final bool highlight;

  @override
  Widget build(BuildContext context) {
    final cs = Theme.of(context).colorScheme;
    return Container(
      padding: padding,
      decoration: BoxDecoration(
        color: cs.surface,
        borderRadius: BorderRadius.circular(kRadius),
        border: Border.all(color: highlight ? cs.primary : Theme.of(context).dividerColor, width: highlight ? 2 : 1),
        boxShadow: ShieldTokens.of(context).glow,
      ),
      child: Material(type: MaterialType.transparency, child: child),
    );
  }
}

/// Severidad con icono + texto (nunca solo color).
class SeverityChip extends StatelessWidget {
  const SeverityChip(this.severity, {super.key});
  final Severity severity;

  @override
  Widget build(BuildContext context) {
    final c = ShieldTokens.of(context).color(severity);
    return Semantics(
      label: 'Severidad: ${severity.label}',
      excludeSemantics: true,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: Space.x3, vertical: Space.x1 + 2),
        decoration: BoxDecoration(
          color: c.withOpacity(0.16),
          borderRadius: BorderRadius.circular(999),
          border: Border.all(color: c),
        ),
        child: Row(mainAxisSize: MainAxisSize.min, children: [
          Icon(severity.icon, size: 16, color: c),
          const SizedBox(width: Space.x1 + 2),
          Text(severity.label, style: Theme.of(context).textTheme.labelMedium?.copyWith(fontWeight: FontWeight.w700)),
        ]),
      ),
    );
  }
}

/// Medidor circular de la nota; cuenta de 0 a [score] (sin animar si se reduce el movimiento).
class ScoreGauge extends StatelessWidget {
  const ScoreGauge({super.key, required this.score, required this.grade, this.size = 180});
  final int score;
  final String grade;
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = ShieldTokens.of(context);
    final color = t.color(score >= 80 ? Severity.ok : (score >= 50 ? Severity.medium : Severity.high));
    final track = Theme.of(context).dividerColor;
    return Semantics(
      label: 'Nota $grade, $score de 100',
      excludeSemantics: true,
      child: TweenAnimationBuilder<double>(
        tween: Tween(begin: 0, end: score.toDouble()),
        duration: reduceMotion(context) ? Duration.zero : const Duration(milliseconds: 1400),
        curve: Curves.easeOutCubic,
        builder: (_, v, __) => SizedBox(
          width: size,
          height: size,
          child: CustomPaint(
            painter: _GaugePainter(v / 100, color, track),
            child: Center(
              child: Column(mainAxisSize: MainAxisSize.min, children: [
                Text(grade,
                    style: Theme.of(context).textTheme.displayMedium?.copyWith(color: color, fontWeight: FontWeight.bold)),
                Text('${v.round()} / 100', style: Theme.of(context).textTheme.bodyMedium),
              ]),
            ),
          ),
        ),
      ),
    );
  }
}

class _GaugePainter extends CustomPainter {
  _GaugePainter(this.pct, this.color, this.track);
  final double pct;
  final Color color, track;

  @override
  void paint(Canvas canvas, Size size) {
    final r = Rect.fromLTWH(10, 10, size.width - 20, size.height - 20);
    final p = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 14
      ..strokeCap = StrokeCap.round;
    canvas.drawArc(r, 0, math.pi * 2, false, p..color = track);
    canvas.drawArc(r, -math.pi / 2, math.pi * 2 * pct, false, p..color = color);
  }

  @override
  bool shouldRepaint(_GaugePainter o) => o.pct != pct || o.color != color || o.track != track;
}

/// Estado vacío con icono, texto y acción opcional.
class EmptyState extends StatelessWidget {
  const EmptyState({super.key, required this.icon, required this.title, required this.message, this.action});
  final IconData icon;
  final String title, message;
  final Widget? action;

  @override
  Widget build(BuildContext context) => Semantics(
        container: true,
        child: Padding(
          padding: const EdgeInsets.all(Space.x6),
          child: Center(
            child: Column(mainAxisSize: MainAxisSize.min, children: [
              Icon(icon, size: 48, color: Theme.of(context).colorScheme.primary),
              const SizedBox(height: Space.x3),
              Text(title, style: Theme.of(context).textTheme.titleLarge, textAlign: TextAlign.center),
              const SizedBox(height: Space.x2),
              Text(message, textAlign: TextAlign.center),
              if (action != null) ...[const SizedBox(height: Space.x4), action!],
            ]),
          ),
        ),
      );
}

/// Bloque de código monoespaciado con botón de copiar.
class CodeSnippet extends StatelessWidget {
  const CodeSnippet(this.code, {super.key});
  final String code;

  @override
  Widget build(BuildContext context) => Container(
        width: double.infinity,
        padding: const EdgeInsets.fromLTRB(Space.x3, Space.x2, Space.x1, Space.x2),
        decoration: BoxDecoration(
          color: Theme.of(context).colorScheme.onSurface.withOpacity(0.07),
          borderRadius: BorderRadius.circular(10),
        ),
        child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Expanded(child: SelectableText(code, style: ShieldTokens.of(context).mono)),
          IconButton(
            tooltip: 'Copiar',
            icon: const Icon(Icons.copy, size: 18),
            onPressed: () async {
              await Clipboard.setData(ClipboardData(text: code));
              if (context.mounted) {
                ScaffoldMessenger.of(context)
                    .showSnackBar(const SnackBar(content: Text('Copiado'), duration: Duration(seconds: 1)));
              }
            },
          ),
        ]),
      );
}

/// Radar animado mientras se escanea (estático con "reducir movimiento").
class RadarScan extends StatefulWidget {
  const RadarScan({super.key, this.size = 120});
  final double size;
  @override
  State<RadarScan> createState() => _RadarScanState();
}

class _RadarScanState extends State<RadarScan> with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(vsync: this, duration: const Duration(seconds: 2));

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (reduceMotion(context)) {
      _c.stop();
    } else if (!_c.isAnimating) {
      _c.repeat();
    }
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Semantics(
        label: 'Escaneando el sitio',
        liveRegion: true,
        excludeSemantics: true,
        child: AnimatedBuilder(
          animation: _c,
          builder: (_, __) => CustomPaint(
            size: Size.square(widget.size),
            painter: _RadarPainter(_c.value * 2 * math.pi, Theme.of(context).colorScheme.primary),
          ),
        ),
      );
}

class _RadarPainter extends CustomPainter {
  _RadarPainter(this.angle, this.color);
  final double angle;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final c = size.center(Offset.zero);
    final r = size.width / 2;
    final ring = Paint()
      ..style = PaintingStyle.stroke
      ..color = color.withOpacity(0.4);
    for (final k in [1.0, 0.66, 0.33]) {
      canvas.drawCircle(c, r * k, ring);
    }
    final rect = Rect.fromCircle(center: c, radius: r);
    canvas.drawCircle(
      c,
      r,
      Paint()
        ..shader = SweepGradient(
          startAngle: 0,
          endAngle: math.pi * 2,
          colors: [color.withOpacity(0), color.withOpacity(0.55)],
          transform: GradientRotation(angle),
        ).createShader(rect),
    );
  }

  @override
  bool shouldRepaint(_RadarPainter o) => o.angle != angle || o.color != color;
}

/// Tarjeta de plan (Gratis / Pro / Agency).
class PlanCard extends StatelessWidget {
  const PlanCard({
    super.key,
    required this.name,
    required this.price,
    required this.features,
    this.note,
    this.highlighted = false,
    this.cta = 'Elegir',
    this.onTap,
  });
  final String name, price, cta;
  final String? note;
  final List<String> features;
  final bool highlighted;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final tt = Theme.of(context).textTheme;
    return SurfaceCard(
      highlight: highlighted,
      padding: const EdgeInsets.all(Space.x6),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Row(children: [
          Expanded(child: Text(name, style: tt.titleLarge)),
          if (highlighted)
            Chip(
              label: const Text('Popular'),
              backgroundColor: Theme.of(context).colorScheme.primary,
              labelStyle: TextStyle(color: Theme.of(context).colorScheme.onPrimary, fontWeight: FontWeight.w700),
            ),
        ]),
        const SizedBox(height: Space.x2),
        Text(price, style: tt.headlineMedium?.copyWith(fontWeight: FontWeight.bold)),
        if (note != null) Text(note!, style: tt.bodySmall),
        const SizedBox(height: Space.x4),
        for (final f in features)
          Padding(
            padding: const EdgeInsets.only(bottom: Space.x2),
            child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Icon(Icons.check, size: 18, color: ShieldTokens.of(context).ok),
              const SizedBox(width: Space.x2),
              Expanded(child: Text(f)),
            ]),
          ),
        const SizedBox(height: Space.x4),
        SizedBox(
          width: double.infinity,
          child: highlighted
              ? FilledButton(onPressed: onTap, child: Text(cta))
              : OutlinedButton(onPressed: onTap, child: Text(cta)),
        ),
      ]),
    );
  }
}
