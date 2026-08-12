
class NewsArticle {
  final String id;
  final String title;
  final String summary;
  final String url;
  final String imageUrl;
  final String source;
  final String sourceDomain;
  final DateTime? publishedAt;
  final DateTime createdAt;
  final double score;
  final List<String> tags;

  const NewsArticle({
    required this.id,
    required this.title,
    required this.summary,
    required this.url,
    required this.imageUrl,
    required this.source,
    required this.sourceDomain,
    this.publishedAt,
    required this.createdAt,
    required this.score,
    required this.tags,
  });

  factory NewsArticle.fromJson(Map<String, dynamic> data) {
    return NewsArticle(
      id: data['id'] as String? ?? '',
      title: data['title'] as String? ?? '',
      summary: data['summary'] as String? ?? '',
      url: data['url'] as String? ?? '',
      imageUrl: data['imageUrl'] as String? ?? '',
      source: data['source'] as String? ?? '',
      sourceDomain: data['sourceDomain'] as String? ?? '',
      publishedAt: _parseDate(data['publishedAt']),
      createdAt: _parseDate(data['createdAt']) ?? DateTime.now(),
      score: (data['score'] as num?)?.toDouble() ?? 0.0,
      tags: List<String>.from(data['tags'] as List? ?? []),
    );
  }

  String get timeAgo {
    final ref = publishedAt ?? createdAt;
    final diff = DateTime.now().difference(ref);
    if (diff.inDays > 0) return '${diff.inDays}d ago';
    if (diff.inHours > 0) return '${diff.inHours}h ago';
    if (diff.inMinutes > 0) return '${diff.inMinutes}m ago';
    return 'Just now';
  }

  String get displaySource =>
      sourceDomain.isNotEmpty ? sourceDomain : source;

  static DateTime? _parseDate(dynamic value) {
    if (value == null) return null;
    if (value is String) return DateTime.tryParse(value)?.toLocal();
    if (value is num && value != 0) return DateTime.fromMillisecondsSinceEpoch(value.toInt());
    return null;
  }
}
