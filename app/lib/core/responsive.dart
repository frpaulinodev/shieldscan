// Breakpoints y movimiento reducido. by FR · FRPROGRAMITY
import 'package:flutter/widgets.dart';

enum Screen { mobile, tablet, desktop }

Screen screenOf(BuildContext c) {
  final w = MediaQuery.sizeOf(c).width;
  return w < 600 ? Screen.mobile : (w < 1024 ? Screen.tablet : Screen.desktop);
}

bool isMobile(BuildContext c) => screenOf(c) == Screen.mobile;

/// Respeta "reducir movimiento" del sistema.
bool reduceMotion(BuildContext c) => MediaQuery.disableAnimationsOf(c);

/// Columnas de una rejilla según el ancho: 1 / 2 / 3.
int columnsOf(BuildContext c) => switch (screenOf(c)) {
      Screen.mobile => 1,
      Screen.tablet => 2,
      Screen.desktop => 3,
    };
