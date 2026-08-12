import 'dart:async';
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:myspace/app/config/api_config.dart';
import 'package:myspace/data/models/news_article.dart';

class NewsService {
  NewsService._();
  static Uri _uri({int limit = 30, String? tag}) => Uri.parse('${ApiConfig.baseUrl}/api/v1/news').replace(queryParameters: {'limit': '$limit', if (tag != null) 'tag': tag});
  static Future<List<NewsArticle>> fetchFeed({int limit = 30}) async { final r=await http.get(_uri(limit:limit)).timeout(const Duration(seconds:20)); if(r.statusCode!=200) throw Exception('Failed to load news (${r.statusCode})'); return (jsonDecode(r.body) as List).map((x)=>NewsArticle.fromJson(x as Map<String,dynamic>)).toList(); }
  static Stream<List<NewsArticle>> feedStream({int limit = 30}) async* { while(true){yield await fetchFeed(limit:limit);await Future<void>.delayed(const Duration(minutes:2));} }
  static Future<List<NewsArticle>> fetchByTag(String tag,{int limit=20}) async { final r=await http.get(_uri(limit:limit,tag:tag)).timeout(const Duration(seconds:20));if(r.statusCode!=200)throw Exception('Failed to load news (${r.statusCode})');return (jsonDecode(r.body)as List).map((x)=>NewsArticle.fromJson(x as Map<String,dynamic>)).toList();}
}
