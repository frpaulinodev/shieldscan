// ignore_for_file: deprecated_member_use
// Tema de la app. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

ThemeData buildTheme() => ThemeData(
      brightness: Brightness.dark,
      colorSchemeSeed: const Color(0xFF00E5A8),
      scaffoldBackgroundColor: const Color(0xFF0B1020),
      textTheme: GoogleFonts.spaceGroteskTextTheme(ThemeData.dark().textTheme),
      useMaterial3: true,
    );
