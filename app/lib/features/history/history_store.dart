// Historial de escaneos de la sesión (en memoria hasta tener auth). by FR · FRPROGRAMITY
import 'package:flutter/foundation.dart';

class ScanEntry {
  const ScanEntry({required this.host, required this.score, required this.grade, required this.at});
  final String host;
  final int score;
  final String grade;
  final DateTime at;
}

class HistoryStore extends ChangeNotifier {
  HistoryStore._();
  static final HistoryStore instance = HistoryStore._();
  factory HistoryStore.forTest() => HistoryStore._();

  final List<ScanEntry> _entries = [];
  List<ScanEntry> get entries => List.unmodifiable(_entries);

  void add(ScanEntry e) {
    _entries.add(e);
    notifyListeners();
  }

  /// Escaneos de un host en orden cronológico.
  List<ScanEntry> forHost(String host) => _entries.where((e) => e.host == host).toList();
}
