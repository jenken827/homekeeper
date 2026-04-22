part of 'demo_bloc.dart';

enum DemoStatus { initial, loading, success, failure }

class DemoState extends Equatable {
  const DemoState({this.status = DemoStatus.initial, this.message = ''});
  final DemoStatus status;
  final String message;

  @override
  List<Object> get props => [status, message];

  DemoState copyWith({DemoStatus? status, String? message}) {
    return DemoState(
      message: message ?? this.message,
      status: status ?? this.status,
    );
  }
}
