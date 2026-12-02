// Cliente HTTP de la API. by FR · FRPROGRAMITY
import 'dart:convert';
import 'package:http/http.dart' as http;

const apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:8080');

class ApiResult {
  const ApiResult(this.ok, this.data, {this.raw = ''});
  final bool ok;
  final String raw;
  final Map<String, dynamic> data;
}

class ApiClient {
  static Future<ApiResult> scan(String url) async {
    final r = await http.post(Uri.parse('$apiUrl/api/scan'),
        headers: {'Content-Type': 'application/json'}, body: jsonEncode({'url': url}));
    final data = jsonDecode(utf8.decode(r.bodyBytes)) as Map<String, dynamic>;
    return ApiResult(r.statusCode == 200, data);
  }

  /// Contadores públicos de impacto (hallazgos detectados, sitios que mejoraron).
  static Future<ApiResult> impact() async {
    final r = await http.get(Uri.parse('$apiUrl/api/impact'));
    return ApiResult(r.statusCode == 200, _json(r.bodyBytes));
  }

  /// Exporta los datos del usuario (JSON). Requiere sesión (cookie `ss_session`).
  static Future<ApiResult> exportData() async {
    final r = await http.get(Uri.parse('$apiUrl/api/account/export'));
    return ApiResult(r.statusCode == 200, _json(r.bodyBytes), raw: utf8.decode(r.bodyBytes));
  }

  /// Borra la cuenta y todos sus datos. Requiere sesión y el token CSRF.
  static Future<ApiResult> deleteAccount({String csrf = ''}) async {
    final r = await http.delete(Uri.parse('$apiUrl/api/account'), headers: {'X-CSRF-Token': csrf});
    return ApiResult(r.statusCode == 204, r.statusCode == 204 ? const {} : _json(r.bodyBytes));
  }

  static Map<String, dynamic> _json(List<int> b) {
    try {
      return jsonDecode(utf8.decode(b)) as Map<String, dynamic>;
    } catch (_) {
      return const {};
    }
  }
}
