import 'package:flutter/services.dart';
import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:material_ui/material_ui.dart';

/// Presentation only. Feature code supplies validation and submission policy.
class AppTextField extends StatelessWidget {
  const AppTextField({
    required this.label,
    this.controller,
    this.focusNode,
    this.hintText,
    this.errorText,
    this.enabled = true,
    this.obscureText = false,
    this.enableSuggestions = true,
    this.autocorrect = true,
    this.suffixIcon,
    this.keyboardType,
    this.textInputAction,
    this.inputFormatters,
    this.validator,
    this.onChanged,
    this.onFieldSubmitted,
    this.autovalidateMode = AutovalidateMode.disabled,
    super.key,
  });

  final String label;
  final TextEditingController? controller;
  final FocusNode? focusNode;
  final String? hintText;
  final String? errorText;
  final bool enabled;
  final bool obscureText;
  final bool enableSuggestions;
  final bool autocorrect;
  final Widget? suffixIcon;
  final TextInputType? keyboardType;
  final TextInputAction? textInputAction;
  final List<TextInputFormatter>? inputFormatters;
  final FormFieldValidator<String>? validator;
  final ValueChanged<String>? onChanged;
  final ValueChanged<String>? onFieldSubmitted;
  final AutovalidateMode autovalidateMode;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    Widget error(String message) => Text(
      message,
      style: AppTypography.bodySmall.copyWith(color: colors.error),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          label,
          style: AppTypography.fieldLabel.copyWith(color: colors.textPrimary),
        ),
        const SizedBox(height: AppSpacing.sm),
        Semantics(
          label: label,
          child: TextFormField(
            controller: controller,
            focusNode: focusNode,
            enabled: enabled,
            obscureText: obscureText,
            enableSuggestions: enableSuggestions && !obscureText,
            autocorrect: autocorrect && !obscureText,
            keyboardType: keyboardType,
            textInputAction: textInputAction,
            inputFormatters: inputFormatters,
            validator: validator,
            autovalidateMode: autovalidateMode,
            onChanged: onChanged,
            onFieldSubmitted: onFieldSubmitted,
            style: AppTypography.body.copyWith(
              color: enabled ? colors.textPrimary : colors.textDisabled,
            ),
            errorBuilder: (context, message) => error(message),
            decoration: InputDecoration(
              hintText: hintText,
              error: errorText == null ? null : error(errorText!),
              suffixIcon: suffixIcon,
            ),
          ),
        ),
      ],
    );
  }
}

/// Visibility is local UI state and never modifies the supplied controller.
class AppPasswordField extends StatefulWidget {
  const AppPasswordField({
    required this.label,
    this.controller,
    this.focusNode,
    this.errorText,
    this.enabled = true,
    this.validator,
    this.onChanged,
    this.textInputAction,
    this.onFieldSubmitted,
    super.key,
  });

  final String label;
  final TextEditingController? controller;
  final FocusNode? focusNode;
  final String? errorText;
  final bool enabled;
  final FormFieldValidator<String>? validator;
  final ValueChanged<String>? onChanged;
  final TextInputAction? textInputAction;
  final ValueChanged<String>? onFieldSubmitted;

  @override
  State<AppPasswordField> createState() => _AppPasswordFieldState();
}

class _AppPasswordFieldState extends State<AppPasswordField> {
  bool _obscure = true;

  @override
  Widget build(BuildContext context) => AppTextField(
    label: widget.label,
    controller: widget.controller,
    focusNode: widget.focusNode,
    errorText: widget.errorText,
    enabled: widget.enabled,
    obscureText: _obscure,
    enableSuggestions: false,
    autocorrect: false,
    validator: widget.validator,
    onChanged: widget.onChanged,
    textInputAction: widget.textInputAction,
    onFieldSubmitted: widget.onFieldSubmitted,
    suffixIcon: IconButton(
      tooltip: _obscure ? 'Tampilkan kata sandi' : 'Sembunyikan kata sandi',
      onPressed: widget.enabled
          ? () => setState(() => _obscure = !_obscure)
          : null,
      icon: Icon(
        _obscure ? Icons.visibility_outlined : Icons.visibility_off_outlined,
      ),
    ),
  );
}
