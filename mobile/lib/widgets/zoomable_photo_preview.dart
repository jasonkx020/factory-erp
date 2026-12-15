import 'dart:typed_data';

import 'package:flutter/material.dart';

/// 页内可缩放预览：双指手势 + 放大/缩小/复位按钮（不挡表单输入）。
/// 按钮缩放以当前可视区域中心为焦点，中心点画面保持不动。
class ZoomablePhotoPreview extends StatefulWidget {
  const ZoomablePhotoPreview({
    super.key,
    this.networkUrl,
    this.bytes,
    this.height = 190,
  }) : assert(networkUrl != null || bytes != null);

  final String? networkUrl;
  final Uint8List? bytes;
  final double height;

  @override
  State<ZoomablePhotoPreview> createState() => _ZoomablePhotoPreviewState();
}

class _ZoomablePhotoPreviewState extends State<ZoomablePhotoPreview> {
  static const _minScale = 1.0;
  static const _maxScale = 4.0;
  static const _step = 0.4;

  final _transform = TransformationController();
  final _viewerKey = GlobalKey();

  @override
  void dispose() {
    _transform.dispose();
    super.dispose();
  }

  double get _scale {
    final s = _transform.value.getMaxScaleOnAxis();
    return s <= 0 ? 1.0 : s;
  }

  Size _viewportSize() {
    final box = _viewerKey.currentContext?.findRenderObject() as RenderBox?;
    if (box != null && box.hasSize) return box.size;
    return Size(MediaQuery.sizeOf(context).width, widget.height);
  }

  /// 相对当前比例缩放，焦点为视口中心对应的画面点（中心不动）。
  void _zoomBy(double delta) {
    final oldScale = _scale;
    final newScale = (oldScale + delta).clamp(_minScale, _maxScale);
    if ((newScale - oldScale).abs() < 1e-6) return;
    final factor = newScale / oldScale;

    final size = _viewportSize();
    final focalViewport = Offset(size.width / 2, size.height / 2);
    final focalScene = _transform.toScene(focalViewport);

    final matrix = _transform.value.clone();
    // M' = M * T(focal) * S(factor) * T(-focal) → 场景点 focal 的视口位置不变
    matrix
      ..translateByDouble(focalScene.dx, focalScene.dy, 0, 1)
      ..scaleByDouble(factor, factor, 1, 1)
      ..translateByDouble(-focalScene.dx, -focalScene.dy, 0, 1);

    setState(() => _transform.value = matrix);
  }

  void _reset() {
    setState(() => _transform.value = Matrix4.identity());
  }

  @override
  Widget build(BuildContext context) {
    return Material(
      color: Colors.black12,
      borderRadius: BorderRadius.circular(8),
      clipBehavior: Clip.antiAlias,
      child: SizedBox(
        height: widget.height,
        width: double.infinity,
        child: Stack(
          children: [
            Positioned.fill(
              child: InteractiveViewer(
                key: _viewerKey,
                transformationController: _transform,
                minScale: _minScale,
                maxScale: _maxScale,
                onInteractionEnd: (_) => setState(() {}),
                child: widget.bytes != null
                    ? Image.memory(
                        widget.bytes!,
                        fit: BoxFit.contain,
                        height: widget.height,
                        width: double.infinity,
                      )
                    : Image.network(
                        widget.networkUrl!,
                        fit: BoxFit.contain,
                        height: widget.height,
                        width: double.infinity,
                        errorBuilder: (context, error, stackTrace) => SizedBox(
                          height: widget.height,
                          child: const Center(child: Icon(Icons.broken_image_outlined)),
                        ),
                      ),
              ),
            ),
            Positioned(
              right: 6,
              bottom: 6,
              child: Material(
                color: Colors.black54,
                borderRadius: BorderRadius.circular(20),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    IconButton(
                      visualDensity: VisualDensity.compact,
                      tooltip: '缩小',
                      onPressed: _scale <= _minScale + 0.01 ? null : () => _zoomBy(-_step),
                      icon: const Icon(Icons.remove, color: Colors.white, size: 20),
                    ),
                    IconButton(
                      visualDensity: VisualDensity.compact,
                      tooltip: '复位',
                      onPressed: _scale <= 1.01 ? null : _reset,
                      icon: const Icon(Icons.fit_screen, color: Colors.white, size: 18),
                    ),
                    IconButton(
                      visualDensity: VisualDensity.compact,
                      tooltip: '放大',
                      onPressed: _scale >= _maxScale - 0.01 ? null : () => _zoomBy(_step),
                      icon: const Icon(Icons.add, color: Colors.white, size: 20),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
