import 'package:flutter/material.dart';

class SenderPage extends StatelessWidget {
  const SenderPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const Padding(
      padding: EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('A 端离线发码'),
          SizedBox(height: 12),
          TextField(
            maxLines: 4,
            decoration: InputDecoration(
              border: OutlineInputBorder(),
              labelText: '输入 100 位数字串',
            ),
          ),
          SizedBox(height: 12),
          FilledButton(
            onPressed: null,
            child: Text('生成音频'),
          ),
        ],
      ),
    );
  }
}
