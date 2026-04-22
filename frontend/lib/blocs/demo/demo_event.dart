part of 'demo_bloc.dart';

class DemoEvent {
  const DemoEvent();
}

class DemoAddEvent extends DemoEvent {
  const DemoAddEvent(this.name, this.email);
  final String name;
  final String email;
}
