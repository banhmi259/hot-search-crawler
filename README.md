# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-18 07:54**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [官方通报哈尔滨猪肉事件](https://s.weibo.com/weibo?q=%23%E5%AE%98%E6%96%B9%E9%80%9A%E6%8A%A5%E5%93%88%E5%B0%94%E6%BB%A8%E7%8C%AA%E8%82%89%E4%BA%8B%E4%BB%B6%23) — 109.3万 · 热
2. [后会友期正片删光文王线](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E6%AD%A3%E7%89%87%E5%88%A0%E5%85%89%E6%96%87%E7%8E%8B%E7%BA%BF%23) — 81.6万 · 热
3. [统筹好近中远期发展](https://s.weibo.com/weibo?q=%23%E7%BB%9F%E7%AD%B9%E5%A5%BD%E8%BF%91%E4%B8%AD%E8%BF%9C%E6%9C%9F%E5%8F%91%E5%B1%95%23) — 60.3万
4. [智驾免费将成历史](https://s.weibo.com/weibo?q=%E6%99%BA%E9%A9%BE%E5%85%8D%E8%B4%B9%E5%B0%86%E6%88%90%E5%8E%86%E5%8F%B2) — 47.5万
5. [杨紫内娱唯一拥有四大平台顶级爆剧](https://s.weibo.com/weibo?q=%23%E6%9D%A8%E7%B4%AB%E5%86%85%E5%A8%B1%E5%94%AF%E4%B8%80%E6%8B%A5%E6%9C%89%E5%9B%9B%E5%A4%A7%E5%B9%B3%E5%8F%B0%E9%A1%B6%E7%BA%A7%E7%88%86%E5%89%A7%23) — 43.6万 · 新
6. [宇树科技35亿买理财研发不足3亿](https://s.weibo.com/weibo?q=%E5%AE%87%E6%A0%91%E7%A7%91%E6%8A%8035%E4%BA%BF%E4%B9%B0%E7%90%86%E8%B4%A2%E7%A0%94%E5%8F%91%E4%B8%8D%E8%B6%B33%E4%BA%BF) — 31.3万
7. [上海女子买54元彩票中1717万大奖](https://s.weibo.com/weibo?q=%23%E4%B8%8A%E6%B5%B7%E5%A5%B3%E5%AD%90%E4%B9%B054%E5%85%83%E5%BD%A9%E7%A5%A8%E4%B8%AD1717%E4%B8%87%E5%A4%A7%E5%A5%96%23) — 30.7万 · 新
8. [苹果收紧Apple账户限制](https://s.weibo.com/weibo?q=%23%E8%8B%B9%E6%9E%9C%E6%94%B6%E7%B4%A7Apple%E8%B4%A6%E6%88%B7%E9%99%90%E5%88%B6%23) — 30.1万
9. [一天三顿热饭把德国女友逼疯了](https://s.weibo.com/weibo?q=%E4%B8%80%E5%A4%A9%E4%B8%89%E9%A1%BF%E7%83%AD%E9%A5%AD%E6%8A%8A%E5%BE%B7%E5%9B%BD%E5%A5%B3%E5%8F%8B%E9%80%BC%E7%96%AF%E4%BA%86) — 21.1万
10. [霍震霆卸任港奥委会会长霍启刚接棒](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E9%9C%87%E9%9C%86%E5%8D%B8%E4%BB%BB%E6%B8%AF%E5%A5%A5%E5%A7%94%E4%BC%9A%E4%BC%9A%E9%95%BF%E9%9C%8D%E5%90%AF%E5%88%9A%E6%8E%A5%E6%A3%92%23) — 19.9万
11. [王大陆](https://s.weibo.com/weibo?q=%E7%8E%8B%E5%A4%A7%E9%99%86) — 19.9万 · 热
12. [LGD置顶](https://s.weibo.com/weibo?q=%23LGD%E7%BD%AE%E9%A1%B6%23) — 18.9万 · 新
13. [高迪晒账户余额](https://s.weibo.com/weibo?q=%23%E9%AB%98%E8%BF%AA%E6%99%92%E8%B4%A6%E6%88%B7%E4%BD%99%E9%A2%9D%23) — 17.9万 · 新
14. [LGD猫猫谈S12K争议](https://s.weibo.com/weibo?q=%23LGD%E7%8C%AB%E7%8C%AB%E8%B0%88S12K%E4%BA%89%E8%AE%AE%23) — 17.8万 · 新
15. [怪不得老一辈觉得考公简单](https://s.weibo.com/weibo?q=%E6%80%AA%E4%B8%8D%E5%BE%97%E8%80%81%E4%B8%80%E8%BE%88%E8%A7%89%E5%BE%97%E8%80%83%E5%85%AC%E7%AE%80%E5%8D%95) — 17万
16. [LGD猫猫](https://s.weibo.com/weibo?q=LGD%E7%8C%AB%E7%8C%AB) — 16.7万 · 新
17. [凌杀回应白小纯赢了](https://s.weibo.com/weibo?q=%23%E5%87%8C%E6%9D%80%E5%9B%9E%E5%BA%94%E7%99%BD%E5%B0%8F%E7%BA%AF%E8%B5%A2%E4%BA%86%23) — 16.1万
18. [英伟达美股盘前大涨](https://s.weibo.com/weibo?q=%E8%8B%B1%E4%BC%9F%E8%BE%BE%E7%BE%8E%E8%82%A1%E7%9B%98%E5%89%8D%E5%A4%A7%E6%B6%A8) — 15.8万
19. [星星人春晚吉祥物](https://s.weibo.com/weibo?q=%23%E6%98%9F%E6%98%9F%E4%BA%BA%E6%98%A5%E6%99%9A%E5%90%89%E7%A5%A5%E7%89%A9%23) — 13.6万 · 晚会
20. [美国四州起诉OpenAI等AI企业](https://s.weibo.com/weibo?q=%E7%BE%8E%E5%9B%BD%E5%9B%9B%E5%B7%9E%E8%B5%B7%E8%AF%89OpenAI%E7%AD%89AI%E4%BC%81%E4%B8%9A) — 13.2万 · 新
21. [中国人更瘦却更易得糖尿病](https://s.weibo.com/weibo?q=%E4%B8%AD%E5%9B%BD%E4%BA%BA%E6%9B%B4%E7%98%A6%E5%8D%B4%E6%9B%B4%E6%98%93%E5%BE%97%E7%B3%96%E5%B0%BF%E7%97%85) — 13.1万
22. [LGD老板回应凌杀比赛争议](https://s.weibo.com/weibo?q=%23LGD%E8%80%81%E6%9D%BF%E5%9B%9E%E5%BA%94%E5%87%8C%E6%9D%80%E6%AF%94%E8%B5%9B%E4%BA%89%E8%AE%AE%23) — 13.1万 · 新
23. [云初令大结局口碑](https://s.weibo.com/weibo?q=%23%E4%BA%91%E5%88%9D%E4%BB%A4%E5%A4%A7%E7%BB%93%E5%B1%80%E5%8F%A3%E7%A2%91%23) — 12.8万 · 剧集
24. [薛记炒货被韩国人包围了](https://s.weibo.com/weibo?q=%23%E8%96%9B%E8%AE%B0%E7%82%92%E8%B4%A7%E8%A2%AB%E9%9F%A9%E5%9B%BD%E4%BA%BA%E5%8C%85%E5%9B%B4%E4%BA%86%23) — 12.5万
25. [高迪回应与大美离婚](https://s.weibo.com/weibo?q=%23%E9%AB%98%E8%BF%AA%E5%9B%9E%E5%BA%94%E4%B8%8E%E5%A4%A7%E7%BE%8E%E7%A6%BB%E5%A9%9A%23) — 11.9万
26. [雪中悍刀行](https://s.weibo.com/weibo?q=%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C) — 11.8万
27. [中国高水平开放释放澎湃新动能](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E9%AB%98%E6%B0%B4%E5%B9%B3%E5%BC%80%E6%94%BE%E9%87%8A%E6%94%BE%E6%BE%8E%E6%B9%83%E6%96%B0%E5%8A%A8%E8%83%BD%23) — 10.8万
28. [死亡数月留学生曾向校方发性内容邮件](https://s.weibo.com/weibo?q=%23%E6%AD%BB%E4%BA%A1%E6%95%B0%E6%9C%88%E7%95%99%E5%AD%A6%E7%94%9F%E6%9B%BE%E5%90%91%E6%A0%A1%E6%96%B9%E5%8F%91%E6%80%A7%E5%86%85%E5%AE%B9%E9%82%AE%E4%BB%B6%23) — 9.3万
29. [Viper EDG](https://s.weibo.com/weibo?q=Viper+EDG) — 8.6万
30. [英伟达市值大增3520亿美元](https://s.weibo.com/weibo?q=%23%E8%8B%B1%E4%BC%9F%E8%BE%BE%E5%B8%82%E5%80%BC%E5%A4%A7%E5%A2%9E3520%E4%BA%BF%E7%BE%8E%E5%85%83%23) — 8.5万 · 新
31. [云初令](https://s.weibo.com/weibo?q=%E4%BA%91%E5%88%9D%E4%BB%A4) — 8.2万 · 新
32. [原来真的有人出生就自带全妆](https://s.weibo.com/weibo?q=%23%E5%8E%9F%E6%9D%A5%E7%9C%9F%E7%9A%84%E6%9C%89%E4%BA%BA%E5%87%BA%E7%94%9F%E5%B0%B1%E8%87%AA%E5%B8%A6%E5%85%A8%E5%A6%86%23) — 8.2万 · 新
33. [王楚然17年艺考已经是一脸星相](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B617%E5%B9%B4%E8%89%BA%E8%80%83%E5%B7%B2%E7%BB%8F%E6%98%AF%E4%B8%80%E8%84%B8%E6%98%9F%E7%9B%B8%23) — 8.2万
34. [粉丝呼吁PEL官方给LGD道歉](https://s.weibo.com/weibo?q=%E7%B2%89%E4%B8%9D%E5%91%BC%E5%90%81PEL%E5%AE%98%E6%96%B9%E7%BB%99LGD%E9%81%93%E6%AD%89) — 8.1万 · 新
35. [暴雪大暴雪再来袭](https://s.weibo.com/weibo?q=%23%E6%9A%B4%E9%9B%AA%E5%A4%A7%E6%9A%B4%E9%9B%AA%E5%86%8D%E6%9D%A5%E8%A2%AD%23) — 8.1万 · 新
36. [云初令剧组给虞书欣庆生](https://s.weibo.com/weibo?q=%23%E4%BA%91%E5%88%9D%E4%BB%A4%E5%89%A7%E7%BB%84%E7%BB%99%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%BA%86%E7%94%9F%23) — 8.1万
37. [900多吨货病猪肉究竟占比多少](https://s.weibo.com/weibo?q=%23900%E5%A4%9A%E5%90%A8%E8%B4%A7%E7%97%85%E7%8C%AA%E8%82%89%E7%A9%B6%E7%AB%9F%E5%8D%A0%E6%AF%94%E5%A4%9A%E5%B0%91%23) — 8.1万
38. [发明这个攒钱法的人是天才](https://s.weibo.com/weibo?q=%E5%8F%91%E6%98%8E%E8%BF%99%E4%B8%AA%E6%94%92%E9%92%B1%E6%B3%95%E7%9A%84%E4%BA%BA%E6%98%AF%E5%A4%A9%E6%89%8D) — 8万
39. [狗子去医院看病遇见狮子出尽洋相](https://s.weibo.com/weibo?q=%23%E7%8B%97%E5%AD%90%E5%8E%BB%E5%8C%BB%E9%99%A2%E7%9C%8B%E7%97%85%E9%81%87%E8%A7%81%E7%8B%AE%E5%AD%90%E5%87%BA%E5%B0%BD%E6%B4%8B%E7%9B%B8%23) — 7.6万 · 新
40. [霍启刚回应接棒父亲压力](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%90%AF%E5%88%9A%E5%9B%9E%E5%BA%94%E6%8E%A5%E6%A3%92%E7%88%B6%E4%BA%B2%E5%8E%8B%E5%8A%9B%23) — 7万
41. [哈尔滨病猪事件急需一个明确答案](https://s.weibo.com/weibo?q=%23%E5%93%88%E5%B0%94%E6%BB%A8%E7%97%85%E7%8C%AA%E4%BA%8B%E4%BB%B6%E6%80%A5%E9%9C%80%E4%B8%80%E4%B8%AA%E6%98%8E%E7%A1%AE%E7%AD%94%E6%A1%88%23) — 6.8万
42. [死亡数月被发现中国留学生长期独居](https://s.weibo.com/weibo?q=%23%E6%AD%BB%E4%BA%A1%E6%95%B0%E6%9C%88%E8%A2%AB%E5%8F%91%E7%8E%B0%E4%B8%AD%E5%9B%BD%E7%95%99%E5%AD%A6%E7%94%9F%E9%95%BF%E6%9C%9F%E7%8B%AC%E5%B1%85%23) — 6.6万
43. [凌杀输给白小纯的原因](https://s.weibo.com/weibo?q=%23%E5%87%8C%E6%9D%80%E8%BE%93%E7%BB%99%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%9A%84%E5%8E%9F%E5%9B%A0%23) — 6.5万
44. [王一博独占乐华62.5%激励额度](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E4%B8%80%E5%8D%9A%E7%8B%AC%E5%8D%A0%E4%B9%90%E5%8D%8E62.5%25%E6%BF%80%E5%8A%B1%E9%A2%9D%E5%BA%A6%23) — 6.3万 · 新
45. [白鹿海外下沉市场口碑](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E6%B5%B7%E5%A4%96%E4%B8%8B%E6%B2%89%E5%B8%82%E5%9C%BA%E5%8F%A3%E7%A2%91%23) — 6.3万 · 新
46. [关晓彤回应工作室请高人了](https://s.weibo.com/weibo?q=%23%E5%85%B3%E6%99%93%E5%BD%A4%E5%9B%9E%E5%BA%94%E5%B7%A5%E4%BD%9C%E5%AE%A4%E8%AF%B7%E9%AB%98%E4%BA%BA%E4%BA%86%23) — 6.3万 · 新
47. [赵心童创两项纪录](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E5%BF%83%E7%AB%A5%E5%88%9B%E4%B8%A4%E9%A1%B9%E7%BA%AA%E5%BD%95%23) — 6万 · 新
48. [复联5豆瓣评分低于牛来](https://s.weibo.com/weibo?q=%E5%A4%8D%E8%81%945%E8%B1%86%E7%93%A3%E8%AF%84%E5%88%86%E4%BD%8E%E4%BA%8E%E7%89%9B%E6%9D%A5) — 5.8万 · 电影
49. [歌手2027名单](https://s.weibo.com/weibo?q=%23%E6%AD%8C%E6%89%8B2027%E5%90%8D%E5%8D%95%23) — 5.8万 · 综艺
50. [虞书欣只剩一部待播剧了](https://s.weibo.com/weibo?q=%23%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%8F%AA%E5%89%A9%E4%B8%80%E9%83%A8%E5%BE%85%E6%92%AD%E5%89%A7%E4%BA%86%23) — 5.8万 · 剧集

### 抖音

1. [卢拉回应拒绝签署G20宣言](https://www.douyin.com/search/%E5%8D%A2%E6%8B%89%E5%9B%9E%E5%BA%94%E6%8B%92%E7%BB%9D%E7%AD%BE%E7%BD%B2G20%E5%AE%A3%E8%A8%80) — 1110.9万
2. [伦纳德接受左膝关节镜手术](https://www.douyin.com/search/%E4%BC%A6%E7%BA%B3%E5%BE%B7%E6%8E%A5%E5%8F%97%E5%B7%A6%E8%86%9D%E5%85%B3%E8%8A%82%E9%95%9C%E6%89%8B%E6%9C%AF) — 1110.9万
3. [东北冰浮堪称抗冻挑战](https://www.douyin.com/search/%E4%B8%9C%E5%8C%97%E5%86%B0%E6%B5%AE%E5%A0%AA%E7%A7%B0%E6%8A%97%E5%86%BB%E6%8C%91%E6%88%98) — 1074.7万
4. [数看2026三农成绩单](https://www.douyin.com/search/%E6%95%B0%E7%9C%8B2026%E4%B8%89%E5%86%9C%E6%88%90%E7%BB%A9%E5%8D%95) — 1074万
5. [抖音热点记忆2026](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E7%83%AD%E7%82%B9%E8%AE%B0%E5%BF%862026) — 1072.5万
6. [就好像你曾在我隔壁的班级](https://www.douyin.com/search/%E5%B0%B1%E5%A5%BD%E5%83%8F%E4%BD%A0%E6%9B%BE%E5%9C%A8%E6%88%91%E9%9A%94%E5%A3%81%E7%9A%84%E7%8F%AD%E7%BA%A7) — 1008.6万
7. [东北猫冬美食大赏](https://www.douyin.com/search/%E4%B8%9C%E5%8C%97%E7%8C%AB%E5%86%AC%E7%BE%8E%E9%A3%9F%E5%A4%A7%E8%B5%8F) — 985.8万
8. [2026旅行收官特别鸣谢](https://www.douyin.com/search/2026%E6%97%85%E8%A1%8C%E6%94%B6%E5%AE%98%E7%89%B9%E5%88%AB%E9%B8%A3%E8%B0%A2) — 854.6万
9. [展示我的跨年穿搭](https://www.douyin.com/search/%E5%B1%95%E7%A4%BA%E6%88%91%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) — 842.5万
10. [我国团队刷新超导转变温度纪录](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E5%9B%A2%E9%98%9F%E5%88%B7%E6%96%B0%E8%B6%85%E5%AF%BC%E8%BD%AC%E5%8F%98%E6%B8%A9%E5%BA%A6%E7%BA%AA%E5%BD%95) — 835万
11. [菲律宾副总统莎拉被弹劾](https://www.douyin.com/search/%E8%8F%B2%E5%BE%8B%E5%AE%BE%E5%89%AF%E6%80%BB%E7%BB%9F%E8%8E%8E%E6%8B%89%E8%A2%AB%E5%BC%B9%E5%8A%BE) — 820.9万
12. [湖北本轮强降雪为什么这么强](https://www.douyin.com/search/%E6%B9%96%E5%8C%97%E6%9C%AC%E8%BD%AE%E5%BC%BA%E9%99%8D%E9%9B%AA%E4%B8%BA%E4%BB%80%E4%B9%88%E8%BF%99%E4%B9%88%E5%BC%BA) — 785.2万
13. [巴黎球星K77入驻抖音](https://www.douyin.com/search/%E5%B7%B4%E9%BB%8E%E7%90%83%E6%98%9FK77%E5%85%A5%E9%A9%BB%E6%8A%96%E9%9F%B3) — 782万
14. [湖北将再迎大范围雨雪天气](https://www.douyin.com/search/%E6%B9%96%E5%8C%97%E5%B0%86%E5%86%8D%E8%BF%8E%E5%A4%A7%E8%8C%83%E5%9B%B4%E9%9B%A8%E9%9B%AA%E5%A4%A9%E6%B0%94) — 781.6万
15. [谢霆锋广州演唱会](https://www.douyin.com/search/%E8%B0%A2%E9%9C%86%E9%94%8B%E5%B9%BF%E5%B7%9E%E6%BC%94%E5%94%B1%E4%BC%9A) — 779.5万
16. [云初令破万全员发福利](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E7%A0%B4%E4%B8%87%E5%85%A8%E5%91%98%E5%8F%91%E7%A6%8F%E5%88%A9) — 777.9万
17. [白小纯6:5胜凌杀晋级16强](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF6:5%E8%83%9C%E5%87%8C%E6%9D%80%E6%99%8B%E7%BA%A716%E5%BC%BA) — 777.2万
18. [雪中悍刀行动画开播](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E5%BC%80%E6%92%AD) — 776.3万
19. [女摄的权威我先知先觉](https://www.douyin.com/search/%E5%A5%B3%E6%91%84%E7%9A%84%E6%9D%83%E5%A8%81%E6%88%91%E5%85%88%E7%9F%A5%E5%85%88%E8%A7%89) — 776万
20. [从夯到拉锐评复联5全角色](https://www.douyin.com/search/%E4%BB%8E%E5%A4%AF%E5%88%B0%E6%8B%89%E9%94%90%E8%AF%84%E5%A4%8D%E8%81%945%E5%85%A8%E8%A7%92%E8%89%B2) — 775.4万
21. [陈泽coke等齐聚纯竞技之夜](https://www.douyin.com/search/%E9%99%88%E6%B3%BDcoke%E7%AD%89%E9%BD%90%E8%81%9A%E7%BA%AF%E7%AB%9E%E6%8A%80%E4%B9%8B%E5%A4%9C) — 774.7万
22. [后浪挑战24小时集体搬家](https://www.douyin.com/search/%E5%90%8E%E6%B5%AA%E6%8C%91%E6%88%9824%E5%B0%8F%E6%97%B6%E9%9B%86%E4%BD%93%E6%90%AC%E5%AE%B6) — 772.9万
23. [深度解析雪中动画细节](https://www.douyin.com/search/%E6%B7%B1%E5%BA%A6%E8%A7%A3%E6%9E%90%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E7%BB%86%E8%8A%82) — 772.6万
24. [一发千蛋是不是难度超标了](https://www.douyin.com/search/%E4%B8%80%E5%8F%91%E5%8D%83%E8%9B%8B%E6%98%AF%E4%B8%8D%E6%98%AF%E9%9A%BE%E5%BA%A6%E8%B6%85%E6%A0%87%E4%BA%86) — 772.5万
25. [全抖音异人大集结](https://www.douyin.com/search/%E5%85%A8%E6%8A%96%E9%9F%B3%E5%BC%82%E4%BA%BA%E5%A4%A7%E9%9B%86%E7%BB%93) — 772.3万
26. [陈浚铭好强的表情管理](https://www.douyin.com/search/%E9%99%88%E6%B5%9A%E9%93%AD%E5%A5%BD%E5%BC%BA%E7%9A%84%E8%A1%A8%E6%83%85%E7%AE%A1%E7%90%86) — 772万
27. [AL官宣打野Tarzan正式离队](https://www.douyin.com/search/AL%E5%AE%98%E5%AE%A3%E6%89%93%E9%87%8ETarzan%E6%AD%A3%E5%BC%8F%E7%A6%BB%E9%98%9F) — 771.8万
28. [唐国强王辉聊雍正王朝往事](https://www.douyin.com/search/%E5%94%90%E5%9B%BD%E5%BC%BA%E7%8E%8B%E8%BE%89%E8%81%8A%E9%9B%8D%E6%AD%A3%E7%8E%8B%E6%9C%9D%E5%BE%80%E4%BA%8B) — 771.5万
29. [火影冬日我爱罗全技能爆料](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%86%AC%E6%97%A5%E6%88%91%E7%88%B1%E7%BD%97%E5%85%A8%E6%8A%80%E8%83%BD%E7%88%86%E6%96%99) — 771.4万
30. [甜妹都来挑战兔帽分屏手势舞](https://www.douyin.com/search/%E7%94%9C%E5%A6%B9%E9%83%BD%E6%9D%A5%E6%8C%91%E6%88%98%E5%85%94%E5%B8%BD%E5%88%86%E5%B1%8F%E6%89%8B%E5%8A%BF%E8%88%9E) — 771.3万
31. [这是我的专属火花圣诞树](https://www.douyin.com/search/%E8%BF%99%E6%98%AF%E6%88%91%E7%9A%84%E4%B8%93%E5%B1%9E%E7%81%AB%E8%8A%B1%E5%9C%A3%E8%AF%9E%E6%A0%91) — 771.2万
32. [川影月评代入感太强我先紧张了](https://www.douyin.com/search/%E5%B7%9D%E5%BD%B1%E6%9C%88%E8%AF%84%E4%BB%A3%E5%85%A5%E6%84%9F%E5%A4%AA%E5%BC%BA%E6%88%91%E5%85%88%E7%B4%A7%E5%BC%A0%E4%BA%86) — 770.4万
33. [许宏宇用Seedance创作AI短片](https://www.douyin.com/search/%E8%AE%B8%E5%AE%8F%E5%AE%87%E7%94%A8Seedance%E5%88%9B%E4%BD%9CAI%E7%9F%AD%E7%89%87) — 770万
34. [男生冬季人夫感穿搭](https://www.douyin.com/search/%E7%94%B7%E7%94%9F%E5%86%AC%E5%AD%A3%E4%BA%BA%E5%A4%AB%E6%84%9F%E7%A9%BF%E6%90%AD) — 769.4万
35. [复联5到底值不值得看](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E5%88%B0%E5%BA%95%E5%80%BC%E4%B8%8D%E5%80%BC%E5%BE%97%E7%9C%8B) — 769.3万
36. [广州风云商战好高能](https://www.douyin.com/search/%E5%B9%BF%E5%B7%9E%E9%A3%8E%E4%BA%91%E5%95%86%E6%88%98%E5%A5%BD%E9%AB%98%E8%83%BD) — 769.2万
37. [豆包工作日活突破1200万](https://www.douyin.com/search/%E8%B1%86%E5%8C%85%E5%B7%A5%E4%BD%9C%E6%97%A5%E6%B4%BB%E7%AA%81%E7%A0%B41200%E4%B8%87) — 769万
38. [甲亢哥称爱中国文化所以说中文](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E7%A7%B0%E7%88%B1%E4%B8%AD%E5%9B%BD%E6%96%87%E5%8C%96%E6%89%80%E4%BB%A5%E8%AF%B4%E4%B8%AD%E6%96%87) — 768.6万
39. [云初令云初的魔王护已上线](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E4%BA%91%E5%88%9D%E7%9A%84%E9%AD%94%E7%8E%8B%E6%8A%A4%E5%B7%B2%E4%B8%8A%E7%BA%BF) — 768.2万
40. [冬日限定鼻涕拉丝显眼包](https://www.douyin.com/search/%E5%86%AC%E6%97%A5%E9%99%90%E5%AE%9A%E9%BC%BB%E6%B6%95%E6%8B%89%E4%B8%9D%E6%98%BE%E7%9C%BC%E5%8C%85) — 767.9万
41. [聊天框发rdj召唤毁灭博士](https://www.douyin.com/search/%E8%81%8A%E5%A4%A9%E6%A1%86%E5%8F%91rdj%E5%8F%AC%E5%94%A4%E6%AF%81%E7%81%AD%E5%8D%9A%E5%A3%AB) — 767.6万
42. [从mj时代进入到rdj时代](https://www.douyin.com/search/%E4%BB%8Emj%E6%97%B6%E4%BB%A3%E8%BF%9B%E5%85%A5%E5%88%B0rdj%E6%97%B6%E4%BB%A3) — 767.1万
43. [全网第一批收到许飞新专辑](https://www.douyin.com/search/%E5%85%A8%E7%BD%91%E7%AC%AC%E4%B8%80%E6%89%B9%E6%94%B6%E5%88%B0%E8%AE%B8%E9%A3%9E%E6%96%B0%E4%B8%93%E8%BE%91) — 766.2万
44. [雪中悍刀行吴素升境杀疯了](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%90%B4%E7%B4%A0%E5%8D%87%E5%A2%83%E6%9D%80%E7%96%AF%E4%BA%86) — 765.7万
45. [复仇者联盟5口碑](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E5%8F%A3%E7%A2%91) — 765.6万
46. [秋冬不露腿穿搭也可以很漂亮](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E4%B8%8D%E9%9C%B2%E8%85%BF%E7%A9%BF%E6%90%AD%E4%B9%9F%E5%8F%AF%E4%BB%A5%E5%BE%88%E6%BC%82%E4%BA%AE) — 765.3万
47. [绣春刀3公布故事背景设定](https://www.douyin.com/search/%E7%BB%A3%E6%98%A5%E5%88%803%E5%85%AC%E5%B8%83%E6%95%85%E4%BA%8B%E8%83%8C%E6%99%AF%E8%AE%BE%E5%AE%9A) — 765.3万
48. [雪地霉豆腐又玩上了](https://www.douyin.com/search/%E9%9B%AA%E5%9C%B0%E9%9C%89%E8%B1%86%E8%85%90%E5%8F%88%E7%8E%A9%E4%B8%8A%E4%BA%86) — 765.2万
49. [2027请按这个力度对我好](https://www.douyin.com/search/2027%E8%AF%B7%E6%8C%89%E8%BF%99%E4%B8%AA%E5%8A%9B%E5%BA%A6%E5%AF%B9%E6%88%91%E5%A5%BD) — 765万
50. [404K团播显眼包解锁综艺副本](https://www.douyin.com/search/404K%E5%9B%A2%E6%92%AD%E6%98%BE%E7%9C%BC%E5%8C%85%E8%A7%A3%E9%94%81%E7%BB%BC%E8%89%BA%E5%89%AF%E6%9C%AC) — 765万

### 小红书

1. [用万能旅行拍照姿势美美出片](https://www.xiaohongshu.com/search_result?keyword=%E7%94%A8%E4%B8%87%E8%83%BD%E6%97%85%E8%A1%8C%E6%8B%8D%E7%85%A7%E5%A7%BF%E5%8A%BF%E7%BE%8E%E7%BE%8E%E5%87%BA%E7%89%87) — 947.5万 · 热
2. [耗时三年拍下古诗词里的中国](https://www.xiaohongshu.com/search_result?keyword=%E8%80%97%E6%97%B6%E4%B8%89%E5%B9%B4%E6%8B%8D%E4%B8%8B%E5%8F%A4%E8%AF%97%E8%AF%8D%E9%87%8C%E7%9A%84%E4%B8%AD%E5%9B%BD) — 934.8万 · 热
3. [我拍到了海鸥雨](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E6%8B%8D%E5%88%B0%E4%BA%86%E6%B5%B7%E9%B8%A5%E9%9B%A8) — 903.2万
4. [超日常美食教程速来get](https://www.xiaohongshu.com/search_result?keyword=%E8%B6%85%E6%97%A5%E5%B8%B8%E7%BE%8E%E9%A3%9F%E6%95%99%E7%A8%8B%E9%80%9F%E6%9D%A5get) — 886万
5. [定格这一刻的日照金山](https://www.xiaohongshu.com/search_result?keyword=%E5%AE%9A%E6%A0%BC%E8%BF%99%E4%B8%80%E5%88%BB%E7%9A%84%E6%97%A5%E7%85%A7%E9%87%91%E5%B1%B1) — 871.1万
6. [你可以永远相信赛里木湖的美景](https://www.xiaohongshu.com/search_result?keyword=%E4%BD%A0%E5%8F%AF%E4%BB%A5%E6%B0%B8%E8%BF%9C%E7%9B%B8%E4%BF%A1%E8%B5%9B%E9%87%8C%E6%9C%A8%E6%B9%96%E7%9A%84%E7%BE%8E%E6%99%AF) — 783.1万 · 热
7. [拼豆上也可以作画了](https://www.xiaohongshu.com/search_result?keyword=%E6%8B%BC%E8%B1%86%E4%B8%8A%E4%B9%9F%E5%8F%AF%E4%BB%A5%E4%BD%9C%E7%94%BB%E4%BA%86) — 749.8万 · 热
8. [我的家庭旅行更像是打副本](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E7%9A%84%E5%AE%B6%E5%BA%AD%E6%97%85%E8%A1%8C%E6%9B%B4%E5%83%8F%E6%98%AF%E6%89%93%E5%89%AF%E6%9C%AC) — 737.1万
9. [原来古诗词里的河南真的存在](https://www.xiaohongshu.com/search_result?keyword=%E5%8E%9F%E6%9D%A5%E5%8F%A4%E8%AF%97%E8%AF%8D%E9%87%8C%E7%9A%84%E6%B2%B3%E5%8D%97%E7%9C%9F%E7%9A%84%E5%AD%98%E5%9C%A8) — 727.8万 · 热
10. [蒸出了奶香爆米花馒头](https://www.xiaohongshu.com/search_result?keyword=%E8%92%B8%E5%87%BA%E4%BA%86%E5%A5%B6%E9%A6%99%E7%88%86%E7%B1%B3%E8%8A%B1%E9%A6%92%E5%A4%B4) — 716.2万 · 热
11. [这可能是江西最被低估的一座山](https://www.xiaohongshu.com/search_result?keyword=%E8%BF%99%E5%8F%AF%E8%83%BD%E6%98%AF%E6%B1%9F%E8%A5%BF%E6%9C%80%E8%A2%AB%E4%BD%8E%E4%BC%B0%E7%9A%84%E4%B8%80%E5%BA%A7%E5%B1%B1) — 703万
12. [海边日落赴一场温柔约会](https://www.xiaohongshu.com/search_result?keyword=%E6%B5%B7%E8%BE%B9%E6%97%A5%E8%90%BD%E8%B5%B4%E4%B8%80%E5%9C%BA%E6%B8%A9%E6%9F%94%E7%BA%A6%E4%BC%9A) — 689.4万 · 热
13. [拼豆也能当火漆印章玩](https://www.xiaohongshu.com/search_result?keyword=%E6%8B%BC%E8%B1%86%E4%B9%9F%E8%83%BD%E5%BD%93%E7%81%AB%E6%BC%86%E5%8D%B0%E7%AB%A0%E7%8E%A9) — 241.7万
14. [我创造了新型遛狗法](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E5%88%9B%E9%80%A0%E4%BA%86%E6%96%B0%E5%9E%8B%E9%81%9B%E7%8B%97%E6%B3%95) — 231.8万 · 热
15. [用镜头捕捉四季如画](https://www.xiaohongshu.com/search_result?keyword=%E7%94%A8%E9%95%9C%E5%A4%B4%E6%8D%95%E6%8D%89%E5%9B%9B%E5%AD%A3%E5%A6%82%E7%94%BB) — 222.8万 · 热
16. [笔墨重现课本诗意](https://www.xiaohongshu.com/search_result?keyword=%E7%AC%94%E5%A2%A8%E9%87%8D%E7%8E%B0%E8%AF%BE%E6%9C%AC%E8%AF%97%E6%84%8F) — 213.5万
17. [拍到了洱海的丁达尔效应](https://www.xiaohongshu.com/search_result?keyword=%E6%8B%8D%E5%88%B0%E4%BA%86%E6%B4%B1%E6%B5%B7%E7%9A%84%E4%B8%81%E8%BE%BE%E5%B0%94%E6%95%88%E5%BA%94) — 203.3万 · 热
18. [珠圆玉润妆完全是淡颜天菜](https://www.xiaohongshu.com/search_result?keyword=%E7%8F%A0%E5%9C%86%E7%8E%89%E6%B6%A6%E5%A6%86%E5%AE%8C%E5%85%A8%E6%98%AF%E6%B7%A1%E9%A2%9C%E5%A4%A9%E8%8F%9C) — 193.8万 · 热
19. [碎钻美甲指尖藏着细碎星光](https://www.xiaohongshu.com/search_result?keyword=%E7%A2%8E%E9%92%BB%E7%BE%8E%E7%94%B2%E6%8C%87%E5%B0%96%E8%97%8F%E7%9D%80%E7%BB%86%E7%A2%8E%E6%98%9F%E5%85%89) — 184.5万
20. [我来当旅行中的颜色猎手](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E6%9D%A5%E5%BD%93%E6%97%85%E8%A1%8C%E4%B8%AD%E7%9A%84%E9%A2%9C%E8%89%B2%E7%8C%8E%E6%89%8B) — 175.7万 · 热

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-18.md)
<!-- END HOTSEARCH -->

## 特性

- **三个平台，一种结构**：微博、抖音、小红书统一为 `rank / title / url / hot / tag`，平台特有字段放进 `extra`。
- **实时与归档分离**：高频运行只发布 Pages 的 `latest.json`，不写 git；每小时才落一份归档（最新归档快照为 `data/latest-hourly.json`），避免仓库历史膨胀。
- **过滤广告**：微博接口里混在 `realtime` 中的推广位（`is_ad=1`）会被剔除，不占榜单名次。
- **限流友好**：识别小红书 `300013` 限流码，不连续重试；普通失败按 2s → 4s → 8s 指数退避。
- **零数据库依赖**：默认写文件，可直接用 GitHub Pages、对象存储或任意静态服务消费。
- **可持续归档**：小时快照 + 按天重建的 `summary.json` + 每日 Markdown 归档，重复运行或补抓都不会污染统计。
- **常驻模式**：`daemon` 子命令按间隔运行，连续失败时自动退避到 15 分钟。

## 快速开始

需要 Go 1.27+。

```bash
git clone https://github.com/solarhell/hot-search-crawler.git
cd hot-search-crawler

# 抓取一次，并更新 README 里的今日热榜
go run ./cmd/hot-search-crawler crawl --update-readme

# 只看看当前数据，不落盘
go run ./cmd/hot-search-crawler crawl --dry-run

# 只生成实时 JSON（用于 Pages 发布，不写小时快照/日报）
go run ./cmd/hot-search-crawler crawl --live --data dist
```

也可以直接安装：

```bash
go install github.com/solarhell/hot-search-crawler/cmd/hot-search-crawler@latest
```

构建二进制：

```bash
go build -o bin/hot-search-crawler ./cmd/hot-search-crawler
./bin/hot-search-crawler crawl
```

## 输出结构

```text
data/
  2026-10-30/
    09.json          # 每小时一次完整抓取（含各平台成功/失败状态）
    10.json
    summary.json     # 当天聚合：最高热度、最好名次、在榜次数、首次/最后出现
  latest-hourly.json # 最近一次小时归档快照；实时数据见 GitHub Pages
archives/
  2026-10-30.md      # 当天热榜 Markdown 归档
README.md            # 标记区间内的今日热榜
```

小时快照：

```json
{
  "schema_version": 1,
  "generated_at": "2026-10-30T09:32:05+08:00",
  "timezone": "Asia/Shanghai",
  "boards": [
    {
      "platform": "weibo",
      "name": "微博",
      "ok": true,
      "fetched_at": "2026-10-30T09:32:05+08:00",
      "elapsed_ms": 126,
      "items": [
        {
          "rank": 1,
          "title": "TES战胜BLG",
          "url": "https://s.weibo.com/weibo?q=TES%E6%88%98%E8%83%9CBLG",
          "hot": 1748429,
          "tag": "新"
        }
      ]
    }
  ]
}
```

抓取失败的平台也会保留在快照里，`ok` 为 `false`，`error` 写原因，`items` 为空数组。单个平台失败不会影响其他平台。

小红书等平台的热度是 `"947.5w"` 这样的文本，`hot` 会归一化成 `9475000`，同时用 `hot_text` 保留原始值。

## 平台说明

| 平台 | 接口 | 热度字段 | 备注 |
| --- | --- | --- | --- |
| 微博 | `weibo.com/ajax/side/hotSearch` | `num` | 使用 Chrome TLS 指纹；过滤 `is_ad=1` |
| 抖音 | `aweme.snssdk.com/aweme/v1/hot/search/list/` | `hot_value` | 只取 `word_list`，不混入“实时上升热点” |
| 小红书 | `edith.xiaohongshu.com/api/sns/v1/search/hot_list` | `score`（`947.5w`） | 复用固定 iOS 设备指纹，可能被限流 |

小红书没有公开热榜接口，`internal/source/xiaohongshu.go` 中的请求头来自客户端抓包。同一设备指纹被间歇性拒绝（`300013`）是常态，程序会按限流处理并保留其他平台的数据。指纹可能随客户端升级失效，届时需要重新抓包，或用 `--sources weibo,douyin` 暂时关闭小红书。

## 命令行

```text
hot-search-crawler crawl [flags]     抓取一次
hot-search-crawler daemon [flags]    常驻定时抓取
hot-search-crawler sources           列出内置平台
hot-search-crawler version           显示版本
```

常用参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--sources` | `weibo,douyin,xiaohongshu` | 启用的平台，逗号分隔 |
| `--top` | `20` | 每个平台保留的条数 |
| `--data` | `data` | 小时快照目录 |
| `--archives` | `archives` | 每日 Markdown 归档目录 |
| `--readme` | `README.md` | README 路径 |
| `--update-readme` | `false` | 把今日热榜写入 README |
| `--live` | `false` | 只写实时 `latest.json`，不生成小时快照/日报/README |
| `--dry-run` | `false` | 只输出快照 JSON，不写文件 |
| `--timeout` | `25s` | 单次请求超时 |
| `--retries` | `2` | 普通失败的重试次数（限流不重试） |
| `--interval` | `30m` | 仅 `daemon`：抓取间隔 |
| `--debug` | `false` | 输出调试日志 |

`crawl` 在至少一个平台成功时返回 0；全部失败返回 1，但失败快照仍会写入，便于排查。`daemon` 不会因单轮失败退出。

## 更新频率与调度

| 数据 | 频率 | 发布位置 | 触发方式 |
| --- | --- | --- | --- |
| 实时快照 | 每 10 分钟 | GitHub Pages `latest.json` | Cloudflare Worker → `live.yml`；GitHub `schedule` `:13/:43` 兜底 |
| 小时归档 | 每小时 | `data/`、`archives/`、README | Cloudflare Worker `:23` + GitHub `schedule` `:47` 兜底 |

GitHub Actions 自带的 `schedule` 是 best-effort：2026 年实测常见延迟 1.5–4.5 小时，低活跃仓库的每小时任务实际每天只跑 4–8 次，丢跑不会留下记录。因此实时链路改为 Cloudflare Worker 调用 `workflow_dispatch`，部署步骤见 **[Cloudflare Worker 文档](deploy/cloudflare-worker/README.md)**；cron-job.org 和 systemd timer 的替代方案见 [外部定时器文档](docs/external-scheduler.md)。

高频运行只发布 Pages，不写 git，原因是单次快照约 24KB，10 分钟一次会让仓库一年增长数百 MB；归档仍保持每小时一份，兼顾历史价值和仓库体积。

## GitHub Actions

仓库内置三个工作流：

- [`live.yml`](.github/workflows/live.yml)：由 Cloudflare Worker 每 10 分钟触发，抓取后只把 `latest.json` 部署到 GitHub Pages，不产生 git 提交；GitHub `schedule` 在 `:13/:43` 做低频兜底。
- [`crawl.yml`](.github/workflows/crawl.yml)：每小时归档，写入小时快照、日报和 README。Cloudflare Worker 在 `:23` 触发，GitHub 自带 `schedule` 在 `:47` 兜底；如果当前小时已有快照则自动跳过，避免重复提交。
- [`test.yml`](.github/workflows/test.yml)：只在代码变更时运行 `go vet` 和 `go test -race`，数据提交不会触发。

第一次使用需要：

1. 在 **Settings → Actions → General** 确认 Workflow permissions 为 **Read and write permissions**。
2. 在 **Settings → Pages** 把 Source 设为 **GitHub Actions**（或运行一次 `live.yml`，按提示授权）。
3. 按 [Cloudflare Worker 部署文档](deploy/cloudflare-worker/README.md) 创建 fine-grained PAT 并部署 Worker；也支持 cron-job.org 或自己的 systemd timer，见 [外部定时器文档](docs/external-scheduler.md)。

### 部署 Cloudflare Worker

```bash
cd deploy/cloudflare-worker
npm install
npx wrangler login
npx wrangler secret put GITHUB_TOKEN
npm run deploy
```

Worker 的两个 cron 会分别触发 `live.yml`（每 10 分钟）和 `crawl.yml`（每小时 :23）。完整说明和失败告警配置见 [deploy/cloudflare-worker/README.md](deploy/cloudflare-worker/README.md)。

如果 GitHub Runner 访问国内接口不稳定，可以在 workflow 中给抓取步骤设置 `HTTPS_PROXY`，surf 会读取标准代理环境变量：

```yaml
- name: Crawl
  env:
    HTTPS_PROXY: ${{ secrets.HTTPS_PROXY }}
  run: go run ./cmd/hot-search-crawler crawl --update-readme
```

## 新增平台

实现 `internal/source.Source`：

```go
type Source interface {
    ID() string
    Name() string
    Fetch(ctx context.Context, limit int) ([]Item, error)
}
```

然后在 `internal/source/registry.go` 的 `All()` 里注册。解析逻辑建议拆成纯函数并用 `testdata/` 中的真实报文做单元测试，HTTP 请求、超时、重试和落盘由框架统一处理。

## 设计取舍

- **每次从小时文件重建日报**：`summary.json` 不是增量合并，而是读取当天所有 `HH.json` 重新聚合。这样重复运行、手动补抓、删除异常快照都不会让统计漂移。
- **广告与空标题在计数前过滤**：`--top` 限制的是有效条目数，不会被推广位占掉名额。
- **限流不重试**：小红书 `300013` 的 `RetryAfter` 是 10 分钟，连续敲门只会延长封禁；普通网络错误才走指数退避。
- **固定北京时间**：文件名和日报统一用 UTC+8，避免服务器时区不同导致目录漂移。

## 免责声明

本项目仅用于学习和技术研究。热搜数据归各平台所有，请遵守目标网站的 robots.txt、服务条款和当地法律法规；不要高频请求、绕过付费能力或用于商业用途。因使用本项目产生的任何后果由使用者自行承担。

## License

[MIT](LICENSE)
