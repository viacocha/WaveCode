import 'package:flutter/material.dart';

import '../modules/receiver/receiver_page.dart';
import '../modules/sender/sender_page.dart';
import '../modules/upload/upload_page.dart';

class WaveCodeApp extends StatelessWidget {
  const WaveCodeApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'WaveCode',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF0E5E6F)),
        useMaterial3: true,
      ),
      home: const HomePage(),
    );
  }
}

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  int _index = 0;

  @override
  Widget build(BuildContext context) {
    const pages = [
      SenderPage(),
      ReceiverPage(),
      UploadPage(),
    ];

    return Scaffold(
      appBar: AppBar(title: const Text('WaveCode')),
      body: pages[_index],
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (value) => setState(() => _index = value),
        destinations: const [
          NavigationDestination(icon: Icon(Icons.graphic_eq), label: '发码'),
          NavigationDestination(icon: Icon(Icons.mic), label: '接收'),
          NavigationDestination(icon: Icon(Icons.cloud_upload), label: '上传'),
        ],
      ),
    );
  }
}
