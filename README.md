# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-04 16:41**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [女子体内发现手套卫健部门已介入](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E4%BD%93%E5%86%85%E5%8F%91%E7%8E%B0%E6%89%8B%E5%A5%97%E5%8D%AB%E5%81%A5%E9%83%A8%E9%97%A8%E5%B7%B2%E4%BB%8B%E5%85%A5%23) — 122.3万 · 新
2. [蔡天凤丈夫听闻判决嚎哭](https://s.weibo.com/weibo?q=%23%E8%94%A1%E5%A4%A9%E5%87%A4%E4%B8%88%E5%A4%AB%E5%90%AC%E9%97%BB%E5%88%A4%E5%86%B3%E5%9A%8E%E5%93%AD%23) — 110.5万 · 新
3. [后会友期中医挂号费](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E4%B8%AD%E5%8C%BB%E6%8C%82%E5%8F%B7%E8%B4%B9%23) — 87.7万 · 新
4. [男子凌晨赤裸上身躺在小区后离世](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E5%87%8C%E6%99%A8%E8%B5%A4%E8%A3%B8%E4%B8%8A%E8%BA%AB%E8%BA%BA%E5%9C%A8%E5%B0%8F%E5%8C%BA%E5%90%8E%E7%A6%BB%E4%B8%96%23) — 81.5万
5. [我把家乡唱给你听](https://s.weibo.com/weibo?q=%23%E6%88%91%E6%8A%8A%E5%AE%B6%E4%B9%A1%E5%94%B1%E7%BB%99%E4%BD%A0%E5%90%AC%23) — 81.5万 · 新
6. [曝无畏九尾一诺春季赛休息](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%97%A0%E7%95%8F%E4%B9%9D%E5%B0%BE%E4%B8%80%E8%AF%BA%E6%98%A5%E5%AD%A3%E8%B5%9B%E4%BC%91%E6%81%AF%23) — 80.5万 · 新
7. [张云龙提醒虞书欣讲话注意](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E4%BA%91%E9%BE%99%E6%8F%90%E9%86%92%E8%99%9E%E4%B9%A6%E6%AC%A3%E8%AE%B2%E8%AF%9D%E6%B3%A8%E6%84%8F%23) — 79.9万 · 剧集
8. [黄仁勋听证会特朗普都看不下去了](https://s.weibo.com/weibo?q=%23%E9%BB%84%E4%BB%81%E5%8B%8B%E5%90%AC%E8%AF%81%E4%BC%9A%E7%89%B9%E6%9C%97%E6%99%AE%E9%83%BD%E7%9C%8B%E4%B8%8D%E4%B8%8B%E5%8E%BB%E4%BA%86%23) — 79.3万 · 新
9. [24岁独居女生被入室杀害遗体已安葬](https://s.weibo.com/weibo?q=%2324%E5%B2%81%E7%8B%AC%E5%B1%85%E5%A5%B3%E7%94%9F%E8%A2%AB%E5%85%A5%E5%AE%A4%E6%9D%80%E5%AE%B3%E9%81%97%E4%BD%93%E5%B7%B2%E5%AE%89%E8%91%AC%23) — 78万 · 新
10. [蔡天凤案宣判](https://s.weibo.com/weibo?q=%23%E8%94%A1%E5%A4%A9%E5%87%A4%E6%A1%88%E5%AE%A3%E5%88%A4%23) — 77.5万
11. [林诗栋穿错球衣逗笑孙颖莎王曼昱](https://s.weibo.com/weibo?q=%23%E6%9E%97%E8%AF%97%E6%A0%8B%E7%A9%BF%E9%94%99%E7%90%83%E8%A1%A3%E9%80%97%E7%AC%91%E5%AD%99%E9%A2%96%E8%8E%8E%E7%8E%8B%E6%9B%BC%E6%98%B1%23) — 76.5万
12. [娜扎这一段比AI还美](https://s.weibo.com/weibo?q=%23%E5%A8%9C%E6%89%8E%E8%BF%99%E4%B8%80%E6%AE%B5%E6%AF%94AI%E8%BF%98%E7%BE%8E%23) — 75.7万 · 新
13. [黄仁勋再次离职概率飙升](https://s.weibo.com/weibo?q=%23%E9%BB%84%E4%BB%81%E5%8B%8B%E5%86%8D%E6%AC%A1%E7%A6%BB%E8%81%8C%E6%A6%82%E7%8E%87%E9%A3%99%E5%8D%87%23) — 75.6万 · 新
14. [孙颖莎说半决赛全力以赴](https://s.weibo.com/weibo?q=%23%E5%AD%99%E9%A2%96%E8%8E%8E%E8%AF%B4%E5%8D%8A%E5%86%B3%E8%B5%9B%E5%85%A8%E5%8A%9B%E4%BB%A5%E8%B5%B4%23) — 74.5万 · 新
15. [曝艺人杂志分成比例这么高](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E8%89%BA%E4%BA%BA%E6%9D%82%E5%BF%97%E5%88%86%E6%88%90%E6%AF%94%E4%BE%8B%E8%BF%99%E4%B9%88%E9%AB%98%23) — 74万 · 新
16. [初代跑男只有杨颖没有综艺和拍戏了](https://s.weibo.com/weibo?q=%23%E5%88%9D%E4%BB%A3%E8%B7%91%E7%94%B7%E5%8F%AA%E6%9C%89%E6%9D%A8%E9%A2%96%E6%B2%A1%E6%9C%89%E7%BB%BC%E8%89%BA%E5%92%8C%E6%8B%8D%E6%88%8F%E4%BA%86%23) — 73.5万 · 热
17. [黎姿改名](https://s.weibo.com/weibo?q=%23%E9%BB%8E%E5%A7%BF%E6%94%B9%E5%90%8D%23) — 73.2万 · 热
18. [黄金这是咋了](https://s.weibo.com/weibo?q=%23%E9%BB%84%E9%87%91%E8%BF%99%E6%98%AF%E5%92%8B%E4%BA%86%23) — 70.5万 · 新
19. [曝青稚与前女友新合照](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E9%9D%92%E7%A8%9A%E4%B8%8E%E5%89%8D%E5%A5%B3%E5%8F%8B%E6%96%B0%E5%90%88%E7%85%A7%23) — 68.5万 · 热
20. [宪法是我们好好生活的底气](https://s.weibo.com/weibo?q=%23%E5%AE%AA%E6%B3%95%E6%98%AF%E6%88%91%E4%BB%AC%E5%A5%BD%E5%A5%BD%E7%94%9F%E6%B4%BB%E7%9A%84%E5%BA%95%E6%B0%94%23) — 68.3万 · 新
21. [梁文锋身价近1.1万亿](https://s.weibo.com/weibo?q=%E6%A2%81%E6%96%87%E9%94%8B%E8%BA%AB%E4%BB%B7%E8%BF%911.1%E4%B8%87%E4%BA%BF) — 65.6万 · 新
22. [两京十五日豆瓣分型](https://s.weibo.com/weibo?q=%23%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E8%B1%86%E7%93%A3%E5%88%86%E5%9E%8B%23) — 62.6万 · 新
23. [白小纯总淘汰榜第三青稚第十](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%80%BB%E6%B7%98%E6%B1%B0%E6%A6%9C%E7%AC%AC%E4%B8%89%E9%9D%92%E7%A8%9A%E7%AC%AC%E5%8D%81) — 60.6万 · 新
24. [币圈量子末日有多危险](https://s.weibo.com/weibo?q=%23%E5%B8%81%E5%9C%88%E9%87%8F%E5%AD%90%E6%9C%AB%E6%97%A5%E6%9C%89%E5%A4%9A%E5%8D%B1%E9%99%A9%23) — 60.1万 · 新
25. [蔡天凤遗体至今仍有部分未找到](https://s.weibo.com/weibo?q=%23%E8%94%A1%E5%A4%A9%E5%87%A4%E9%81%97%E4%BD%93%E8%87%B3%E4%BB%8A%E4%BB%8D%E6%9C%89%E9%83%A8%E5%88%86%E6%9C%AA%E6%89%BE%E5%88%B0%23) — 53.6万 · 新
26. [王楚钦倒地爆冲名场面](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E9%92%A6%E5%80%92%E5%9C%B0%E7%88%86%E5%86%B2%E5%90%8D%E5%9C%BA%E9%9D%A2) — 52.3万
27. [黄仁勋听证会被数十个镜头怼脸拍](https://s.weibo.com/weibo?q=%23%E9%BB%84%E4%BB%81%E5%8B%8B%E5%90%AC%E8%AF%81%E4%BC%9A%E8%A2%AB%E6%95%B0%E5%8D%81%E4%B8%AA%E9%95%9C%E5%A4%B4%E6%80%BC%E8%84%B8%E6%8B%8D%23) — 51.2万 · 新
28. [张恒被押1023天无罪后申请国赔](https://s.weibo.com/weibo?q=%E5%BC%A0%E6%81%92%E8%A2%AB%E6%8A%BC1023%E5%A4%A9%E6%97%A0%E7%BD%AA%E5%90%8E%E7%94%B3%E8%AF%B7%E5%9B%BD%E8%B5%94) — 50.5万 · 热
29. [张凌赫丞磊合作女主全重复了](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E5%87%8C%E8%B5%AB%E4%B8%9E%E7%A3%8A%E5%90%88%E4%BD%9C%E5%A5%B3%E4%B8%BB%E5%85%A8%E9%87%8D%E5%A4%8D%E4%BA%86%23) — 49.1万 · 新
30. [曝张萌文吉儿去波密前吵过架](https://s.weibo.com/weibo?q=%E6%9B%9D%E5%BC%A0%E8%90%8C%E6%96%87%E5%90%89%E5%84%BF%E5%8E%BB%E6%B3%A2%E5%AF%86%E5%89%8D%E5%90%B5%E8%BF%87%E6%9E%B6) — 48.9万 · 热
31. [九尾签对赌协议](https://s.weibo.com/weibo?q=%23%E4%B9%9D%E5%B0%BE%E7%AD%BE%E5%AF%B9%E8%B5%8C%E5%8D%8F%E8%AE%AE%23) — 47.6万
32. [黎姿 冠夫姓](https://s.weibo.com/weibo?q=%E9%BB%8E%E5%A7%BF+%E5%86%A0%E5%A4%AB%E5%A7%93) — 45.9万
33. [长期熬夜易致皮质醇异常升高](https://s.weibo.com/weibo?q=%23%E9%95%BF%E6%9C%9F%E7%86%AC%E5%A4%9C%E6%98%93%E8%87%B4%E7%9A%AE%E8%B4%A8%E9%86%87%E5%BC%82%E5%B8%B8%E5%8D%87%E9%AB%98%23) — 41.7万
34. [曝艺人杂志分成款960万](https://s.weibo.com/weibo?q=%E6%9B%9D%E8%89%BA%E4%BA%BA%E6%9D%82%E5%BF%97%E5%88%86%E6%88%90%E6%AC%BE960%E4%B8%87) — 39.8万 · 新
35. [郑钦文全球女运动员收入榜第5名](https://s.weibo.com/weibo?q=%23%E9%83%91%E9%92%A6%E6%96%87%E5%85%A8%E7%90%83%E5%A5%B3%E8%BF%90%E5%8A%A8%E5%91%98%E6%94%B6%E5%85%A5%E6%A6%9C%E7%AC%AC5%E5%90%8D%23) — 39.1万 · 新
36. [后会友期观察室集体沉默这段](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E8%A7%82%E5%AF%9F%E5%AE%A4%E9%9B%86%E4%BD%93%E6%B2%89%E9%BB%98%E8%BF%99%E6%AE%B5) — 36.1万 · 综艺
37. [旅行青蛙宣布继续运营](https://s.weibo.com/weibo?q=%23%E6%97%85%E8%A1%8C%E9%9D%92%E8%9B%99%E5%AE%A3%E5%B8%83%E7%BB%A7%E7%BB%AD%E8%BF%90%E8%90%A5%23) — 34万
38. [全球女运动员收入榜公布](https://s.weibo.com/weibo?q=%23%E5%85%A8%E7%90%83%E5%A5%B3%E8%BF%90%E5%8A%A8%E5%91%98%E6%94%B6%E5%85%A5%E6%A6%9C%E5%85%AC%E5%B8%83%23) — 33万
39. [许飞重提王牌事件](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E%E9%87%8D%E6%8F%90%E7%8E%8B%E7%89%8C%E4%BA%8B%E4%BB%B6) — 32.9万 · 热
40. [黄仁勋否认婚外情泄密](https://s.weibo.com/weibo?q=%23%E9%BB%84%E4%BB%81%E5%8B%8B%E5%90%A6%E8%AE%A4%E5%A9%9A%E5%A4%96%E6%83%85%E6%B3%84%E5%AF%86%23) — 32.7万 · 新
41. [唐嫣演技](https://s.weibo.com/weibo?q=%E5%94%90%E5%AB%A3%E6%BC%94%E6%8A%80) — 32.6万 · 新
42. [后会友期这个中医真的把我吓到了](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E8%BF%99%E4%B8%AA%E4%B8%AD%E5%8C%BB%E7%9C%9F%E7%9A%84%E6%8A%8A%E6%88%91%E5%90%93%E5%88%B0%E4%BA%86%23) — 32.3万 · 综艺
43. [吴奇隆半夜11点煮泡面](https://s.weibo.com/weibo?q=%23%E5%90%B4%E5%A5%87%E9%9A%86%E5%8D%8A%E5%A4%9C11%E7%82%B9%E7%85%AE%E6%B3%A1%E9%9D%A2%23) — 32.1万 · 新
44. [A股](https://s.weibo.com/weibo?q=A%E8%82%A1) — 31.8万 · 新
45. [Angelababy田嘉瑞合照](https://s.weibo.com/weibo?q=%23Angelababy%E7%94%B0%E5%98%89%E7%91%9E%E5%90%88%E7%85%A7%23) — 31.7万 · 新
46. [七成小林制药受害者肾功能难恢复](https://s.weibo.com/weibo?q=%23%E4%B8%83%E6%88%90%E5%B0%8F%E6%9E%97%E5%88%B6%E8%8D%AF%E5%8F%97%E5%AE%B3%E8%80%85%E8%82%BE%E5%8A%9F%E8%83%BD%E9%9A%BE%E6%81%A2%E5%A4%8D%23) — 30.9万
47. [今年进两个组以上的演员](https://s.weibo.com/weibo?q=%23%E4%BB%8A%E5%B9%B4%E8%BF%9B%E4%B8%A4%E4%B8%AA%E7%BB%84%E4%BB%A5%E4%B8%8A%E7%9A%84%E6%BC%94%E5%91%98%23) — 30.7万
48. [刘雅瑟疑似暗讽后会友期](https://s.weibo.com/weibo?q=%23%E5%88%98%E9%9B%85%E7%91%9F%E7%96%91%E4%BC%BC%E6%9A%97%E8%AE%BD%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%23) — 28.3万 · 新
49. [花儿与少年](https://s.weibo.com/weibo?q=%E8%8A%B1%E5%84%BF%E4%B8%8E%E5%B0%91%E5%B9%B4) — 27.3万 · 综艺
50. [Angelababy白鹿宋雨琦跑男出勤率](https://s.weibo.com/weibo?q=%23Angelababy%E7%99%BD%E9%B9%BF%E5%AE%8B%E9%9B%A8%E7%90%A6%E8%B7%91%E7%94%B7%E5%87%BA%E5%8B%A4%E7%8E%87%23) — 27.2万 · 综艺

### 抖音

1. [张安达6:1赵心童](https://www.douyin.com/search/%E5%BC%A0%E5%AE%89%E8%BE%BE6:1%E8%B5%B5%E5%BF%83%E7%AB%A5) — 1210.7万
2. [一汽大众宝来停产停售](https://www.douyin.com/search/%E4%B8%80%E6%B1%BD%E5%A4%A7%E4%BC%97%E5%AE%9D%E6%9D%A5%E5%81%9C%E4%BA%A7%E5%81%9C%E5%94%AE) — 1171.3万
3. [见到真的乌鸦喝水了](https://www.douyin.com/search/%E8%A7%81%E5%88%B0%E7%9C%9F%E7%9A%84%E4%B9%8C%E9%B8%A6%E5%96%9D%E6%B0%B4%E4%BA%86) — 1150.3万
4. [了不起的中餐正在被世界看见](https://www.douyin.com/search/%E4%BA%86%E4%B8%8D%E8%B5%B7%E7%9A%84%E4%B8%AD%E9%A4%90%E6%AD%A3%E5%9C%A8%E8%A2%AB%E4%B8%96%E7%95%8C%E7%9C%8B%E8%A7%81) — 1137.6万
5. [唐钱婷获短池世锦赛中国队首金](https://www.douyin.com/search/%E5%94%90%E9%92%B1%E5%A9%B7%E8%8E%B7%E7%9F%AD%E6%B1%A0%E4%B8%96%E9%94%A6%E8%B5%9B%E4%B8%AD%E5%9B%BD%E9%98%9F%E9%A6%96%E9%87%91) — 1114万
6. [中餐申遗背后的多重文化内核](https://www.douyin.com/search/%E4%B8%AD%E9%A4%90%E7%94%B3%E9%81%97%E8%83%8C%E5%90%8E%E7%9A%84%E5%A4%9A%E9%87%8D%E6%96%87%E5%8C%96%E5%86%85%E6%A0%B8) — 1087.3万
7. [金铲铲棱彩音乐盛典阵容攻略](https://www.douyin.com/search/%E9%87%91%E9%93%B2%E9%93%B2%E6%A3%B1%E5%BD%A9%E9%9F%B3%E4%B9%90%E7%9B%9B%E5%85%B8%E9%98%B5%E5%AE%B9%E6%94%BB%E7%95%A5) — 1086.7万
8. [哈尔滨迎入冬以来首场大雪](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E8%BF%8E%E5%85%A5%E5%86%AC%E4%BB%A5%E6%9D%A5%E9%A6%96%E5%9C%BA%E5%A4%A7%E9%9B%AA) — 1056.6万
9. [阿什拉夫当选非洲最佳球员](https://www.douyin.com/search/%E9%98%BF%E4%BB%80%E6%8B%89%E5%A4%AB%E5%BD%93%E9%80%89%E9%9D%9E%E6%B4%B2%E6%9C%80%E4%BD%B3%E7%90%83%E5%91%98) — 1041.8万
10. [阿尔山冬日不冻河奇景](https://www.douyin.com/search/%E9%98%BF%E5%B0%94%E5%B1%B1%E5%86%AC%E6%97%A5%E4%B8%8D%E5%86%BB%E6%B2%B3%E5%A5%87%E6%99%AF) — 1029万
11. [黄仁勋听证会上多次称我不记得](https://www.douyin.com/search/%E9%BB%84%E4%BB%81%E5%8B%8B%E5%90%AC%E8%AF%81%E4%BC%9A%E4%B8%8A%E5%A4%9A%E6%AC%A1%E7%A7%B0%E6%88%91%E4%B8%8D%E8%AE%B0%E5%BE%97) — 1024.3万
12. [AI女主米珂穿搭走进现实](https://www.douyin.com/search/AI%E5%A5%B3%E4%B8%BB%E7%B1%B3%E7%8F%82%E7%A9%BF%E6%90%AD%E8%B5%B0%E8%BF%9B%E7%8E%B0%E5%AE%9E) — 913.9万
13. [蔡天凤案3人被判终身监禁](https://www.douyin.com/search/%E8%94%A1%E5%A4%A9%E5%87%A4%E6%A1%883%E4%BA%BA%E8%A2%AB%E5%88%A4%E7%BB%88%E8%BA%AB%E7%9B%91%E7%A6%81) — 913.3万
14. [CF百分大战之夜看爽了](https://www.douyin.com/search/CF%E7%99%BE%E5%88%86%E5%A4%A7%E6%88%98%E4%B9%8B%E5%A4%9C%E7%9C%8B%E7%88%BD%E4%BA%86) — 905.5万
15. [克莱升至NBA历史三分榜第三](https://www.douyin.com/search/%E5%85%8B%E8%8E%B1%E5%8D%87%E8%87%B3NBA%E5%8E%86%E5%8F%B2%E4%B8%89%E5%88%86%E6%A6%9C%E7%AC%AC%E4%B8%89) — 899.6万
16. [最强厄尔尼诺预计持续至明年3月](https://www.douyin.com/search/%E6%9C%80%E5%BC%BA%E5%8E%84%E5%B0%94%E5%B0%BC%E8%AF%BA%E9%A2%84%E8%AE%A1%E6%8C%81%E7%BB%AD%E8%87%B3%E6%98%8E%E5%B9%B43%E6%9C%88) — 892万
17. [星布谷地正式上线](https://www.douyin.com/search/%E6%98%9F%E5%B8%83%E8%B0%B7%E5%9C%B0%E6%AD%A3%E5%BC%8F%E4%B8%8A%E7%BA%BF) — 882.6万
18. [开水烫一下餐具能杀菌吗](https://www.douyin.com/search/%E5%BC%80%E6%B0%B4%E7%83%AB%E4%B8%80%E4%B8%8B%E9%A4%90%E5%85%B7%E8%83%BD%E6%9D%80%E8%8F%8C%E5%90%97) — 869.8万
19. [张展硕破男子400自世界纪录](https://www.douyin.com/search/%E5%BC%A0%E5%B1%95%E7%A1%95%E7%A0%B4%E7%94%B7%E5%AD%90400%E8%87%AA%E4%B8%96%E7%95%8C%E7%BA%AA%E5%BD%95) — 865.7万
20. [张雨霏0.02秒之差错失领奖台](https://www.douyin.com/search/%E5%BC%A0%E9%9B%A8%E9%9C%8F0.02%E7%A7%92%E4%B9%8B%E5%B7%AE%E9%94%99%E5%A4%B1%E9%A2%86%E5%A5%96%E5%8F%B0) — 862.4万
21. [金正恩参观天津市有关企业](https://www.douyin.com/search/%E9%87%91%E6%AD%A3%E6%81%A9%E5%8F%82%E8%A7%82%E5%A4%A9%E6%B4%A5%E5%B8%82%E6%9C%89%E5%85%B3%E4%BC%81%E4%B8%9A) — 858.9万
22. [也是看到小鸡跳团舞了](https://www.douyin.com/search/%E4%B9%9F%E6%98%AF%E7%9C%8B%E5%88%B0%E5%B0%8F%E9%B8%A1%E8%B7%B3%E5%9B%A2%E8%88%9E%E4%BA%86) — 858万
23. [知名主持人那威去世 年仅58岁](https://www.douyin.com/search/%E7%9F%A5%E5%90%8D%E4%B8%BB%E6%8C%81%E4%BA%BA%E9%82%A3%E5%A8%81%E5%8E%BB%E4%B8%96%20%E5%B9%B4%E4%BB%8558%E5%B2%81) — 857.8万
24. [东契奇砍45分赛季首个三双](https://www.douyin.com/search/%E4%B8%9C%E5%A5%91%E5%A5%87%E7%A0%8D45%E5%88%86%E8%B5%9B%E5%AD%A3%E9%A6%96%E4%B8%AA%E4%B8%89%E5%8F%8C) — 831.9万
25. [邓超Angelababy加入猫咪救援队](https://www.douyin.com/search/%E9%82%93%E8%B6%85Angelababy%E5%8A%A0%E5%85%A5%E7%8C%AB%E5%92%AA%E6%95%91%E6%8F%B4%E9%98%9F) — 815.9万
26. [回望18岁终于懂了年轻真好的重量](https://www.douyin.com/search/%E5%9B%9E%E6%9C%9B18%E5%B2%81%E7%BB%88%E4%BA%8E%E6%87%82%E4%BA%86%E5%B9%B4%E8%BD%BB%E7%9C%9F%E5%A5%BD%E7%9A%84%E9%87%8D%E9%87%8F) — 812.3万
27. [此刻的生活抖音二创大赛](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E6%8A%96%E9%9F%B3%E4%BA%8C%E5%88%9B%E5%A4%A7%E8%B5%9B) — 794.7万
28. [一人之下最新话黑管身份揭晓](https://www.douyin.com/search/%E4%B8%80%E4%BA%BA%E4%B9%8B%E4%B8%8B%E6%9C%80%E6%96%B0%E8%AF%9D%E9%BB%91%E7%AE%A1%E8%BA%AB%E4%BB%BD%E6%8F%AD%E6%99%93) — 793.6万
29. [BLG官宣Viper离队](https://www.douyin.com/search/BLG%E5%AE%98%E5%AE%A3Viper%E7%A6%BB%E9%98%9F) — 782.4万
30. [星布谷地开服攻略](https://www.douyin.com/search/%E6%98%9F%E5%B8%83%E8%B0%B7%E5%9C%B0%E5%BC%80%E6%9C%8D%E6%94%BB%E7%95%A5) — 782.4万
31. [王楚钦3:0郭勇](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A63:0%E9%83%AD%E5%8B%87) — 778.8万
32. [厦门晚霞染红整片海滩](https://www.douyin.com/search/%E5%8E%A6%E9%97%A8%E6%99%9A%E9%9C%9E%E6%9F%93%E7%BA%A2%E6%95%B4%E7%89%87%E6%B5%B7%E6%BB%A9) — 778.7万
33. [科学修仙秘诀涨粉20万](https://www.douyin.com/search/%E7%A7%91%E5%AD%A6%E4%BF%AE%E4%BB%99%E7%A7%98%E8%AF%80%E6%B6%A8%E7%B2%8920%E4%B8%87) — 777.8万
34. [复仇者联盟5预售开启](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E9%A2%84%E5%94%AE%E5%BC%80%E5%90%AF) — 777.1万
35. [我就这样暴力长开](https://www.douyin.com/search/%E6%88%91%E5%B0%B1%E8%BF%99%E6%A0%B7%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80) — 775.7万
36. [田曦薇跳了chicken舞](https://www.douyin.com/search/%E7%94%B0%E6%9B%A6%E8%96%87%E8%B7%B3%E4%BA%86chicken%E8%88%9E) — 775.5万
37. [你说的我不够温柔](https://www.douyin.com/search/%E4%BD%A0%E8%AF%B4%E7%9A%84%E6%88%91%E4%B8%8D%E5%A4%9F%E6%B8%A9%E6%9F%94) — 774.7万
38. [风生水起父女人性局太耐品](https://www.douyin.com/search/%E9%A3%8E%E7%94%9F%E6%B0%B4%E8%B5%B7%E7%88%B6%E5%A5%B3%E4%BA%BA%E6%80%A7%E5%B1%80%E5%A4%AA%E8%80%90%E5%93%81) — 774.6万
39. [盲选我的第一套房开出隐藏款](https://www.douyin.com/search/%E7%9B%B2%E9%80%89%E6%88%91%E7%9A%84%E7%AC%AC%E4%B8%80%E5%A5%97%E6%88%BF%E5%BC%80%E5%87%BA%E9%9A%90%E8%97%8F%E6%AC%BE) — 774.3万
40. [喜人奇妙夜3上班穿搭大赏](https://www.douyin.com/search/%E5%96%9C%E4%BA%BA%E5%A5%87%E5%A6%99%E5%A4%9C3%E4%B8%8A%E7%8F%AD%E7%A9%BF%E6%90%AD%E5%A4%A7%E8%B5%8F) — 774.1万
41. [甲亢哥官宣亚洲行](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%AE%98%E5%AE%A3%E4%BA%9A%E6%B4%B2%E8%A1%8C) — 774万
42. [巴彦淖尔鲜辣酱一瓶难求](https://www.douyin.com/search/%E5%B7%B4%E5%BD%A6%E6%B7%96%E5%B0%94%E9%B2%9C%E8%BE%A3%E9%85%B1%E4%B8%80%E7%93%B6%E9%9A%BE%E6%B1%82) — 773.5万
43. [后会友期最新一期全员起哄纯稚](https://www.douyin.com/search/%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E6%9C%80%E6%96%B0%E4%B8%80%E6%9C%9F%E5%85%A8%E5%91%98%E8%B5%B7%E5%93%84%E7%BA%AF%E7%A8%9A) — 773.4万
44. [纯稚手势舞全员开跳](https://www.douyin.com/search/%E7%BA%AF%E7%A8%9A%E6%89%8B%E5%8A%BF%E8%88%9E%E5%85%A8%E5%91%98%E5%BC%80%E8%B7%B3) — 773.3万
45. [此刻的生活首播观后感](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E9%A6%96%E6%92%AD%E8%A7%82%E5%90%8E%E6%84%9F) — 773.1万
46. [鹅毛大雪在阿勒泰具象化了](https://www.douyin.com/search/%E9%B9%85%E6%AF%9B%E5%A4%A7%E9%9B%AA%E5%9C%A8%E9%98%BF%E5%8B%92%E6%B3%B0%E5%85%B7%E8%B1%A1%E5%8C%96%E4%BA%86) — 773.1万
47. [洛克王国S6爆料](https://www.douyin.com/search/%E6%B4%9B%E5%85%8B%E7%8E%8B%E5%9B%BDS6%E7%88%86%E6%96%99) — 773万
48. [暗区突围联动南天门计划](https://www.douyin.com/search/%E6%9A%97%E5%8C%BA%E7%AA%81%E5%9B%B4%E8%81%94%E5%8A%A8%E5%8D%97%E5%A4%A9%E9%97%A8%E8%AE%A1%E5%88%92) — 772.9万
49. [胡先煦贴脸开大提问土豆](https://www.douyin.com/search/%E8%83%A1%E5%85%88%E7%85%A6%E8%B4%B4%E8%84%B8%E5%BC%80%E5%A4%A7%E6%8F%90%E9%97%AE%E5%9C%9F%E8%B1%86) — 772.8万
50. [声生不息第三期舞台](https://www.douyin.com/search/%E5%A3%B0%E7%94%9F%E4%B8%8D%E6%81%AF%E7%AC%AC%E4%B8%89%E6%9C%9F%E8%88%9E%E5%8F%B0) — 772.8万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-04.md)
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
