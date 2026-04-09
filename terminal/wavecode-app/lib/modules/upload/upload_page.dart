import 'package:flutter/material.dart';

class UploadPage extends StatelessWidget {
  const UploadPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const Padding(
      padding: EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('上传与归档'),
          SizedBox(height: 12),
          Text('用于展示解码结果、音频元数据和后台上传状态。'),
        ],
      ),
    );
  }
}
