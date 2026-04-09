import 'package:flutter_test/flutter_test.dart';
import 'package:wavecode_app/app/app.dart';

void main() {
  testWidgets('app renders title', (tester) async {
    await tester.pumpWidget(const WaveCodeApp());
    expect(find.text('WaveCode'), findsOneWidget);
  });
}
