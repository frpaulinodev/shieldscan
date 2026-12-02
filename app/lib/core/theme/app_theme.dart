// ignore_for_file: deprecated_member_use
// Temas claro y oscuro. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import 'tokens.dart';

/// Space Grotesk para títulos, Inter para el cuerpo, JetBrains Mono para código.
/// [fonts] = false evita descargar fuentes (tests).
ThemeData buildTheme(Brightness b, {bool fonts = true}) {
  final dark = b == Brightness.dark;
  final base = dark ? ThemeData.dark().textTheme : ThemeData.light().textTheme;
  final text = dark ? const Color(0xFFE8ECF8) : const Color(0xFF141A2E);
  final scheme = ColorScheme(
    brightness: b,
    primary: dark ? const Color(0xFF00E5A8) : const Color(0xFF00B386),
    onPrimary: const Color(0xFF0B1020), // contraste AA en ambos modos
    secondary: dark ? const Color(0xFF7C5CFF) : const Color(0xFF6A4DF5),
    onSecondary: Colors.white,
    error: dark ? const Color(0xFFFF4D6D) : const Color(0xFFD92D4B),
    onError: dark ? const Color(0xFF0B1020) : Colors.white,
    surface: dark ? const Color(0xFF141A2E) : Colors.white,
    onSurface: text,
  );
  var tt = fonts ? GoogleFonts.interTextTheme(base) : base;
  if (fonts) {
    final head = GoogleFonts.spaceGroteskTextTheme(base);
    tt = tt.copyWith(
      displayLarge: head.displayLarge,
      displayMedium: head.displayMedium,
      displaySmall: head.displaySmall,
      headlineLarge: head.headlineLarge,
      headlineMedium: head.headlineMedium,
      headlineSmall: head.headlineSmall,
      titleLarge: head.titleLarge,
      titleMedium: head.titleMedium,
    );
  }
  tt = tt.apply(bodyColor: text, displayColor: text);
  final tokens = dark ? ShieldTokens.dark : ShieldTokens.light;
  final mono = fonts ? GoogleFonts.jetBrainsMono(fontSize: 13, color: text) : tokens.mono.copyWith(color: text);
  return ThemeData(
    useMaterial3: true,
    brightness: b,
    colorScheme: scheme,
    scaffoldBackgroundColor: dark ? const Color(0xFF0B1020) : const Color(0xFFF7F8FC),
    textTheme: tt,
    dividerColor: text.withOpacity(0.12),
    extensions: [tokens.withMono(mono)],
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: scheme.surface,
      border: OutlineInputBorder(borderRadius: BorderRadius.circular(kRadius)),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        minimumSize: const Size(kTouch, kTouch),
        padding: const EdgeInsets.symmetric(horizontal: Space.x6),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(kRadius)),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        minimumSize: const Size(kTouch, kTouch),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(kRadius)),
      ),
    ),
    textButtonTheme: TextButtonThemeData(style: TextButton.styleFrom(minimumSize: const Size(kTouch, kTouch), foregroundColor: text)),
    iconButtonTheme: IconButtonThemeData(style: IconButton.styleFrom(minimumSize: const Size(kTouch, kTouch))),
  );
}
