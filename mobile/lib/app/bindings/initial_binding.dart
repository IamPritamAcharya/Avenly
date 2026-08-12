import 'package:get/get.dart';
import 'package:avenly/controllers/navigation_controller.dart';
import 'package:avenly/controllers/contest_controller.dart';
import 'package:avenly/controllers/jobs_controller.dart';
import 'package:avenly/controllers/news_controller.dart';
import 'package:avenly/controllers/theme_controller.dart';

class InitialBinding extends Bindings {
  @override
  void dependencies() {
    Get.put(ThemeController());
    Get.lazyPut(() => NavigationController());
    Get.lazyPut(() => ContestController());
    Get.lazyPut(() => JobsController());
    Get.lazyPut(() => NewsController());
  }
}
