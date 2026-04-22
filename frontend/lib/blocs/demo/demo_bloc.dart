import 'package:equatable/equatable.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_skeleton/api/server_repository.dart';

part 'demo_event.dart';
part 'demo_state.dart';

class DemoBloc extends Bloc<DemoEvent, DemoState> {
  DemoBloc(this.serverRepository) : super(DemoState()) {
    on<DemoAddEvent>(_onAdd);
  }

  final ServerRepository serverRepository;

  Future<void> _onAdd(DemoAddEvent event, Emitter<DemoState> emit) async {
    emit(state.copyWith(status: DemoStatus.loading));
    try {
      final res = await serverRepository.demoCreate(
        name: event.name,
        email: event.email,
      );
      if (!res.success) {
        emit(state.copyWith(status: DemoStatus.failure, message: res.message));
        return;
      }
      emit(state.copyWith(status: DemoStatus.success));
    } catch (e) {
      emit(state.copyWith(status: DemoStatus.failure, message: e.toString()));
    }
  }
}
