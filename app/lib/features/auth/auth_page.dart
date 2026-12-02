// ignore_for_file: deprecated_member_use
// Login / Registro. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';

class AuthPage extends StatefulWidget {
  const AuthPage({super.key, this.register = false});
  final bool register;
  @override
  State<AuthPage> createState() => _AuthPageState();
}

class _AuthPageState extends State<AuthPage> {
  final _form = GlobalKey<FormState>();
  final _email = TextEditingController();
  final _pass = TextEditingController();
  late bool _register = widget.register;
  bool _accepted = false;
  bool _termsError = false;
  bool _hide = true;

  @override
  void dispose() {
    _email.dispose();
    _pass.dispose();
    super.dispose();
  }

  void _submit() {
    final ok = _form.currentState!.validate();
    setState(() => _termsError = _register && !_accepted);
    if (!ok || _termsError) return;
    // La API de cuentas aún no está conectada al cliente (ver docs/PENDIENTE-DUENO.md).
    ScaffoldMessenger.of(context).showSnackBar(const SnackBar(
        content: Text('Las cuentas se activarán al conectar el servidor de autenticación.')));
  }

  @override
  Widget build(BuildContext context) => AppShell(
        title: _register ? 'Crear cuenta' : 'Iniciar sesión',
        child: Align(
          alignment: Alignment.topCenter,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 440),
            child: SurfaceCard(
              padding: const EdgeInsets.all(Space.x6),
              child: Form(
                key: _form,
                child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
                  SegmentedButton<bool>(
                    segments: const [
                      ButtonSegment(value: false, label: Text('Entrar')),
                      ButtonSegment(value: true, label: Text('Registrarme')),
                    ],
                    selected: {_register},
                    onSelectionChanged: (v) => setState(() => _register = v.first),
                  ),
                  const SizedBox(height: Space.x4),
                  TextFormField(
                    controller: _email,
                    keyboardType: TextInputType.emailAddress,
                    autofillHints: const [AutofillHints.email],
                    decoration: const InputDecoration(labelText: 'Email', prefixIcon: Icon(Icons.mail_outline)),
                    validator: (v) => RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch((v ?? '').trim())
                        ? null
                        : 'Escribe un email válido.',
                  ),
                  const SizedBox(height: Space.x3),
                  TextFormField(
                    controller: _pass,
                    obscureText: _hide,
                    autofillHints: [_register ? AutofillHints.newPassword : AutofillHints.password],
                    decoration: InputDecoration(
                      labelText: 'Contraseña',
                      prefixIcon: const Icon(Icons.lock_outline),
                      suffixIcon: IconButton(
                        tooltip: _hide ? 'Mostrar contraseña' : 'Ocultar contraseña',
                        icon: Icon(_hide ? Icons.visibility : Icons.visibility_off),
                        onPressed: () => setState(() => _hide = !_hide),
                      ),
                    ),
                    validator: (v) => (v ?? '').length >= 10 ? null : 'Usa al menos 10 caracteres.',
                  ),
                  if (_register) ...[
                    const SizedBox(height: Space.x2),
                    CheckboxListTile(
                      contentPadding: EdgeInsets.zero,
                      controlAffinity: ListTileControlAffinity.leading,
                      value: _accepted,
                      onChanged: (v) => setState(() => _accepted = v ?? false),
                      title: const Text('Acepto los Términos y la Política de Privacidad'),
                    ),
                    if (_termsError)
                      Text('Debes aceptar para crear la cuenta.',
                          style: TextStyle(color: Theme.of(context).colorScheme.error)),
                    Wrap(children: [
                      TextButton(onPressed: () => context.go('/legal/terminos'), child: const Text('Términos')),
                      TextButton(onPressed: () => context.go('/legal/privacidad'), child: const Text('Privacidad')),
                    ]),
                  ],
                  const SizedBox(height: Space.x4),
                  FilledButton(onPressed: _submit, child: Text(_register ? 'Crear cuenta' : 'Entrar')),
                ]),
              ),
            ),
          ),
        ),
      );
}

/// Acciones de cuenta (inyectables en tests).
class AccountActions {
  const AccountActions({this.export = ApiClient.exportData, this.delete = _delete});
  final Future<ApiResult> Function() export;
  final Future<ApiResult> Function() delete;
  static Future<ApiResult> _delete() => ApiClient.deleteAccount();
}

/// Cuenta: plan, exportar datos y borrar cuenta.
class AccountPage extends StatelessWidget {
  const AccountPage({super.key, this.actions = const AccountActions()});
  final AccountActions actions;

  void _info(BuildContext c, String m) => ScaffoldMessenger.of(c).showSnackBar(SnackBar(content: Text(m)));

  Future<void> _export(BuildContext context) async {
    try {
      final r = await actions.export();
      if (!context.mounted) return;
      if (!r.ok) return _info(context, 'Inicia sesión para exportar tus datos.');
      await showDialog<void>(
        context: context,
        builder: (d) => AlertDialog(
          title: const Text('Tus datos (JSON)'),
          content: SingleChildScrollView(child: CodeSnippet(r.raw)),
          actions: [TextButton(onPressed: () => Navigator.pop(d), child: const Text('Cerrar'))],
        ),
      );
    } catch (_) {
      if (context.mounted) _info(context, 'No se pudo conectar. Inténtalo de nuevo.');
    }
  }

  Future<void> _delete(BuildContext context) async {
    try {
      final r = await actions.delete();
      if (!context.mounted) return;
      if (!r.ok) return _info(context, 'Inicia sesión para borrar tu cuenta.');
      _info(context, 'Tu cuenta y tus datos fueron borrados.');
      context.go('/');
    } catch (_) {
      if (context.mounted) _info(context, 'No se pudo conectar. Inténtalo de nuevo.');
    }
  }

  @override
  Widget build(BuildContext context) => AppShell(
        title: 'Cuenta',
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          SurfaceCard(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Sesión', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: Space.x2),
              const Text('No has iniciado sesión. Plan: Gratis.'),
              const SizedBox(height: Space.x3),
              Wrap(spacing: Space.x3, runSpacing: Space.x3, children: [
                FilledButton(onPressed: () => context.go('/acceso'), child: const Text('Iniciar sesión')),
                OutlinedButton(onPressed: () => context.go('/facturacion'), child: const Text('Facturación')),
              ]),
            ]),
          ),
          const SizedBox(height: Space.x4),
          SurfaceCard(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Tus datos', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: Space.x2),
              const Text('Puedes descargar una copia de tus datos o borrar tu cuenta y tus escaneos.'),
              const SizedBox(height: Space.x3),
              Wrap(spacing: Space.x3, runSpacing: Space.x3, children: [
                OutlinedButton.icon(
                  icon: const Icon(Icons.download),
                  label: const Text('Exportar mis datos'),
                  onPressed: () => _export(context),
                ),
                OutlinedButton.icon(
                  icon: Icon(Icons.delete_outline, color: Theme.of(context).colorScheme.error),
                  label: const Text('Borrar mi cuenta'),
                  onPressed: () => showDialog<void>(
                    context: context,
                    builder: (d) => AlertDialog(
                      title: const Text('¿Borrar tu cuenta?'),
                      content: const Text('Se eliminarán tu cuenta y tus escaneos. No se puede deshacer.'),
                      actions: [
                        TextButton(onPressed: () => Navigator.pop(d), child: const Text('Cancelar')),
                        FilledButton(
                          onPressed: () {
                            Navigator.pop(d);
                            _delete(context);
                          },
                          child: const Text('Borrar'),
                        ),
                      ],
                    ),
                  ),
                ),
              ]),
            ]),
          ),
        ]),
      );
}
