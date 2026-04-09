import 'package:flutter/material.dart';

class ReceiverPage extends StatelessWidget {
  const ReceiverPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const Padding(
      padding: EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('B 端录音接收'),
          SizedBox(height: 12),
          FilledButton(
            onPressed: null,
            child: Text('开始录音'),
          ),
          SizedBox(height: 12),
          Text('等待接入 SDK 解码流程。'),
        ],
      ),
    );
  }
}
