// Estado del escaneo (Riverpod). by FR · FRPROGRAMITY
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api_client.dart';
import '../history/history_store.dart';

enum ScanStatus { idle, loading, error, done }

class ScanState {
  const ScanState({this.status = ScanStatus.idle, this.host = '', this.report, this.error});
  final ScanStatus status;
  final String host;
  final Map<String, dynamic>? report;
  final String? error;
}

/// Función que llama a la API; se reemplaza en tests.
final scanFnProvider = Provider<Future<ApiResult> Function(String)>((_) => ApiClient.scan);

class ScanController extends Notifier<ScanState> {
  @override
  ScanState build() => const ScanState();

  /// Devuelve true si el escaneo terminó bien.
  Future<bool> scan(String input) async {
    final host = input.trim();
    if (host.isEmpty) {
      state = const ScanState(status: ScanStatus.error, error: 'Escribe el dominio que quieres revisar.');
      return false;
    }
    state = ScanState(status: ScanStatus.loading, host: host);
    try {
      final res = await ref.read(scanFnProvider)(host);
      if (!res.ok) {
        state = ScanState(status: ScanStatus.error, host: host, error: '${res.data['error'] ?? 'Error al escanear.'}');
        return false;
      }
      HistoryStore.instance.add(ScanEntry(
        host: host,
        score: (res.data['score'] as num).toInt(),
        grade: res.data['grade'] as String,
        at: DateTime.now(),
      ));
      state = ScanState(status: ScanStatus.done, host: host, report: res.data);
      return true;
    } catch (_) {
      state = ScanState(status: ScanStatus.error, host: host, error: 'No se pudo conectar con el servidor.');
      return false;
    }
  }
}

final scanProvider = NotifierProvider<ScanController, ScanState>(ScanController.new);
