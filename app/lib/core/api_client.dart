// Cliente HTTP de la API. by FR · FRPROGRAMITY
import 'dart:convert';
import 'package:http/http.dart' as http;

const apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:8080');

class ApiResult {
  const ApiResult(this.ok, this.data);
  final bool ok;
  final Map<String, dynamic> data;
}

class ApiClient {
  static Future<ApiResult> scan(String url) async {
    final r = await http.post(Uri.parse('$apiUrl/api/scan'),
        headers: {'Content-Type': 'application/json'}, body: jsonEncode({'url': url}));
    final data = jsonDecode(utf8.decode(r.bodyBytes)) as Map<String, dynamic>;
    return ApiResult(r.statusCode == 200, data);
  }
}
