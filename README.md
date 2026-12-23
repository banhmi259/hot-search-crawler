# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-23 14:34**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [陌生人凌晨从床上抬走女子送戒瘾机构](https://s.weibo.com/weibo?q=%23%E9%99%8C%E7%94%9F%E4%BA%BA%E5%87%8C%E6%99%A8%E4%BB%8E%E5%BA%8A%E4%B8%8A%E6%8A%AC%E8%B5%B0%E5%A5%B3%E5%AD%90%E9%80%81%E6%88%92%E7%98%BE%E6%9C%BA%E6%9E%84%23) — 152.7万 · 热
2. [中国半导体行业协会呼吁反制](https://s.weibo.com/weibo?q=%E4%B8%AD%E5%9B%BD%E5%8D%8A%E5%AF%BC%E4%BD%93%E8%A1%8C%E4%B8%9A%E5%8D%8F%E4%BC%9A%E5%91%BC%E5%90%81%E5%8F%8D%E5%88%B6) — 115.2万
3. [徐刘蔚被双开](https://s.weibo.com/weibo?q=%23%E5%BE%90%E5%88%98%E8%94%9A%E8%A2%AB%E5%8F%8C%E5%BC%80%23) — 88.7万
4. [浏阳烟花厂爆炸57栋工库房连环爆](https://s.weibo.com/weibo?q=%E6%B5%8F%E9%98%B3%E7%83%9F%E8%8A%B1%E5%8E%82%E7%88%86%E7%82%B857%E6%A0%8B%E5%B7%A5%E5%BA%93%E6%88%BF%E8%BF%9E%E7%8E%AF%E7%88%86) — 86.4万 · 新
5. [一分钟见证中国力量](https://s.weibo.com/weibo?q=%23%E4%B8%80%E5%88%86%E9%92%9F%E8%A7%81%E8%AF%81%E4%B8%AD%E5%9B%BD%E5%8A%9B%E9%87%8F%23) — 72.1万
6. [我国邮政快递市场规模持续壮大](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%9B%BD%E9%82%AE%E6%94%BF%E5%BF%AB%E9%80%92%E5%B8%82%E5%9C%BA%E8%A7%84%E6%A8%A1%E6%8C%81%E7%BB%AD%E5%A3%AE%E5%A4%A7%23) — 68.1万
7. [白小纯破亿](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%A0%B4%E4%BA%BF%23) — 66.9万
8. [小孩最大的挫折可能来自父母](https://s.weibo.com/weibo?q=%E5%B0%8F%E5%AD%A9%E6%9C%80%E5%A4%A7%E7%9A%84%E6%8C%AB%E6%8A%98%E5%8F%AF%E8%83%BD%E6%9D%A5%E8%87%AA%E7%88%B6%E6%AF%8D) — 52万
9. [我从未如此讨厌AI](https://s.weibo.com/weibo?q=%E6%88%91%E4%BB%8E%E6%9C%AA%E5%A6%82%E6%AD%A4%E8%AE%A8%E5%8E%8CAI) — 51.7万
10. [女子存款少1700元涉事行长已道歉](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E5%AD%98%E6%AC%BE%E5%B0%911700%E5%85%83%E6%B6%89%E4%BA%8B%E8%A1%8C%E9%95%BF%E5%B7%B2%E9%81%93%E6%AD%89%23) — 35.8万
11. [王楚然 出圈](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E7%84%B6+%E5%87%BA%E5%9C%88) — 33.4万 · 热
12. [逼生3胎男子称心疼妻子熬夜上班](https://s.weibo.com/weibo?q=%23%E9%80%BC%E7%94%9F3%E8%83%8E%E7%94%B7%E5%AD%90%E7%A7%B0%E5%BF%83%E7%96%BC%E5%A6%BB%E5%AD%90%E7%86%AC%E5%A4%9C%E4%B8%8A%E7%8F%AD%23) — 32.9万 · 新
13. [父亲回应花4万把女儿送戒瘾机构](https://s.weibo.com/weibo?q=%23%E7%88%B6%E4%BA%B2%E5%9B%9E%E5%BA%94%E8%8A%B14%E4%B8%87%E6%8A%8A%E5%A5%B3%E5%84%BF%E9%80%81%E6%88%92%E7%98%BE%E6%9C%BA%E6%9E%84%23) — 28.1万
14. [老人被送医女儿才知其花380万做美容](https://s.weibo.com/weibo?q=%23%E8%80%81%E4%BA%BA%E8%A2%AB%E9%80%81%E5%8C%BB%E5%A5%B3%E5%84%BF%E6%89%8D%E7%9F%A5%E5%85%B6%E8%8A%B1380%E4%B8%87%E5%81%9A%E7%BE%8E%E5%AE%B9%23) — 26.1万
15. [胡锡进回应中国半导体行业协会声明](https://s.weibo.com/weibo?q=%23%E8%83%A1%E9%94%A1%E8%BF%9B%E5%9B%9E%E5%BA%94%E4%B8%AD%E5%9B%BD%E5%8D%8A%E5%AF%BC%E4%BD%93%E8%A1%8C%E4%B8%9A%E5%8D%8F%E4%BC%9A%E5%A3%B0%E6%98%8E%23) — 26.1万 · 新
16. [喜人奇妙夜3](https://s.weibo.com/weibo?q=%E5%96%9C%E4%BA%BA%E5%A5%87%E5%A6%99%E5%A4%9C3) — 26.1万 · 新
17. [才发现唐嫣今年播了三部剧](https://s.weibo.com/weibo?q=%23%E6%89%8D%E5%8F%91%E7%8E%B0%E5%94%90%E5%AB%A3%E4%BB%8A%E5%B9%B4%E6%92%AD%E4%BA%86%E4%B8%89%E9%83%A8%E5%89%A7%23) — 26万 · 新
18. [沈腾夫妇和白敬亭聚餐](https://s.weibo.com/weibo?q=%23%E6%B2%88%E8%85%BE%E5%A4%AB%E5%A6%87%E5%92%8C%E7%99%BD%E6%95%AC%E4%BA%AD%E8%81%9A%E9%A4%90%23) — 26万 · 新
19. [肖战方辟谣与经纪人传闻](https://s.weibo.com/weibo?q=%23%E8%82%96%E6%88%98%E6%96%B9%E8%BE%9F%E8%B0%A3%E4%B8%8E%E7%BB%8F%E7%BA%AA%E4%BA%BA%E4%BC%A0%E9%97%BB%23) — 26万
20. [A股](https://s.weibo.com/weibo?q=A%E8%82%A1) — 26万 · 新
21. [曝虞书欣不告张昊玥的原因](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%B8%8D%E5%91%8A%E5%BC%A0%E6%98%8A%E7%8E%A5%E7%9A%84%E5%8E%9F%E5%9B%A0%23) — 25.9万 · 新
22. [孙千一分钟过六个品](https://s.weibo.com/weibo?q=%23%E5%AD%99%E5%8D%83%E4%B8%80%E5%88%86%E9%92%9F%E8%BF%87%E5%85%AD%E4%B8%AA%E5%93%81%23) — 25.9万
23. [成毅李乃文对词走戏完整过程](https://s.weibo.com/weibo?q=%23%E6%88%90%E6%AF%85%E6%9D%8E%E4%B9%83%E6%96%87%E5%AF%B9%E8%AF%8D%E8%B5%B0%E6%88%8F%E5%AE%8C%E6%95%B4%E8%BF%87%E7%A8%8B%23) — 25.9万 · 剧集
24. [王安宇被那英公开处刑](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AE%89%E5%AE%87%E8%A2%AB%E9%82%A3%E8%8B%B1%E5%85%AC%E5%BC%80%E5%A4%84%E5%88%91%23) — 25.9万 · 综艺
25. [女子存12万少1700拒上门协商](https://s.weibo.com/weibo?q=%E5%A5%B3%E5%AD%90%E5%AD%9812%E4%B8%87%E5%B0%911700%E6%8B%92%E4%B8%8A%E9%97%A8%E5%8D%8F%E5%95%86) — 25.9万
26. [刘德华女儿现身红馆](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%BE%B7%E5%8D%8E%E5%A5%B3%E5%84%BF%E7%8E%B0%E8%BA%AB%E7%BA%A2%E9%A6%86%23) — 25.8万 · 新
27. [31岁女子被送戒瘾机构遭17名教官殴打](https://s.weibo.com/weibo?q=%2331%E5%B2%81%E5%A5%B3%E5%AD%90%E8%A2%AB%E9%80%81%E6%88%92%E7%98%BE%E6%9C%BA%E6%9E%84%E9%81%AD17%E5%90%8D%E6%95%99%E5%AE%98%E6%AE%B4%E6%89%93%23) — 25.8万 · 新
28. [芳名三九定档1月1日](https://s.weibo.com/weibo?q=%23%E8%8A%B3%E5%90%8D%E4%B8%89%E4%B9%9D%E5%AE%9A%E6%A1%A31%E6%9C%881%E6%97%A5%23) — 25.8万 · 新
29. [李乃文批评演员不对词戳中了谁](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E4%B9%83%E6%96%87%E6%89%B9%E8%AF%84%E6%BC%94%E5%91%98%E4%B8%8D%E5%AF%B9%E8%AF%8D%E6%88%B3%E4%B8%AD%E4%BA%86%E8%B0%81%23) — 25.8万 · 新
30. [向佐弟弟向佑十几年来首次为父亲庆生](https://s.weibo.com/weibo?q=%23%E5%90%91%E4%BD%90%E5%BC%9F%E5%BC%9F%E5%90%91%E4%BD%91%E5%8D%81%E5%87%A0%E5%B9%B4%E6%9D%A5%E9%A6%96%E6%AC%A1%E4%B8%BA%E7%88%B6%E4%BA%B2%E5%BA%86%E7%94%9F%23) — 25.8万
31. [羊年春晚不选喜羊羊选星星人](https://s.weibo.com/weibo?q=%23%E7%BE%8A%E5%B9%B4%E6%98%A5%E6%99%9A%E4%B8%8D%E9%80%89%E5%96%9C%E7%BE%8A%E7%BE%8A%E9%80%89%E6%98%9F%E6%98%9F%E4%BA%BA%23) — 25.8万 · 热
32. [学生违规吃馒头事件校方道歉](https://s.weibo.com/weibo?q=%23%E5%AD%A6%E7%94%9F%E8%BF%9D%E8%A7%84%E5%90%83%E9%A6%92%E5%A4%B4%E4%BA%8B%E4%BB%B6%E6%A0%A1%E6%96%B9%E9%81%93%E6%AD%89%23) — 25.7万
33. [喜羊羊官方 你发了我发什么](https://s.weibo.com/weibo?q=%E5%96%9C%E7%BE%8A%E7%BE%8A%E5%AE%98%E6%96%B9+%E4%BD%A0%E5%8F%91%E4%BA%86%E6%88%91%E5%8F%91%E4%BB%80%E4%B9%88) — 25.7万 · 晚会
34. [厉娜20年老粉脱粉](https://s.weibo.com/weibo?q=%23%E5%8E%89%E5%A8%9C20%E5%B9%B4%E8%80%81%E7%B2%89%E8%84%B1%E7%B2%89%23) — 25.7万 · 新
35. [蔡磊确诊初期尝试肚扣大缸疗法](https://s.weibo.com/weibo?q=%23%E8%94%A1%E7%A3%8A%E7%A1%AE%E8%AF%8A%E5%88%9D%E6%9C%9F%E5%B0%9D%E8%AF%95%E8%82%9A%E6%89%A3%E5%A4%A7%E7%BC%B8%E7%96%97%E6%B3%95%23) — 25.7万 · 新
36. [原来断掉的腿是这样接回去的](https://s.weibo.com/weibo?q=%23%E5%8E%9F%E6%9D%A5%E6%96%AD%E6%8E%89%E7%9A%84%E8%85%BF%E6%98%AF%E8%BF%99%E6%A0%B7%E6%8E%A5%E5%9B%9E%E5%8E%BB%E7%9A%84%23) — 25.7万
37. [中日关系不存在什么政经分离](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E6%97%A5%E5%85%B3%E7%B3%BB%E4%B8%8D%E5%AD%98%E5%9C%A8%E4%BB%80%E4%B9%88%E6%94%BF%E7%BB%8F%E5%88%86%E7%A6%BB%23) — 23.7万
38. [关晓彤星光大赏衣服如果换成斜肩的](https://s.weibo.com/weibo?q=%23%E5%85%B3%E6%99%93%E5%BD%A4%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E8%A1%A3%E6%9C%8D%E5%A6%82%E6%9E%9C%E6%8D%A2%E6%88%90%E6%96%9C%E8%82%A9%E7%9A%84%23) — 23.6万 · 盛典
39. [没想到白小纯商业号召力这么强](https://s.weibo.com/weibo?q=%23%E6%B2%A1%E6%83%B3%E5%88%B0%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%95%86%E4%B8%9A%E5%8F%B7%E5%8F%AC%E5%8A%9B%E8%BF%99%E4%B9%88%E5%BC%BA%23) — 23.3万 · 新
40. [理想高管谈追觅年入400亿却崩了](https://s.weibo.com/weibo?q=%23%E7%90%86%E6%83%B3%E9%AB%98%E7%AE%A1%E8%B0%88%E8%BF%BD%E8%A7%85%E5%B9%B4%E5%85%A5400%E4%BA%BF%E5%8D%B4%E5%B4%A9%E4%BA%86%23) — 22.9万
41. [司马懿直播被封禁](https://s.weibo.com/weibo?q=%E5%8F%B8%E9%A9%AC%E6%87%BF%E7%9B%B4%E6%92%AD%E8%A2%AB%E5%B0%81%E7%A6%81) — 22.6万 · 热
42. [追觅年收入400亿怎么就崩了](https://s.weibo.com/weibo?q=%E8%BF%BD%E8%A7%85%E5%B9%B4%E6%94%B6%E5%85%A5400%E4%BA%BF%E6%80%8E%E4%B9%88%E5%B0%B1%E5%B4%A9%E4%BA%86) — 21.5万 · 新
43. [王楚然一步三摇](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E4%B8%80%E6%AD%A5%E4%B8%89%E6%91%87%23) — 21.4万
44. [张萌自曝得了10年激素依赖性皮炎](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E8%90%8C%E8%87%AA%E6%9B%9D%E5%BE%97%E4%BA%8610%E5%B9%B4%E6%BF%80%E7%B4%A0%E4%BE%9D%E8%B5%96%E6%80%A7%E7%9A%AE%E7%82%8E%23) — 20.6万
45. [李乃文成毅走戏两个人吵美了](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E4%B9%83%E6%96%87%E6%88%90%E6%AF%85%E8%B5%B0%E6%88%8F%E4%B8%A4%E4%B8%AA%E4%BA%BA%E5%90%B5%E7%BE%8E%E4%BA%86%23) — 20万 · 剧集
46. [美国芯片管制遭盟友抵制](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%9B%BD%E8%8A%AF%E7%89%87%E7%AE%A1%E5%88%B6%E9%81%AD%E7%9B%9F%E5%8F%8B%E6%8A%B5%E5%88%B6%23) — 19万
47. [多地医保缴费年限延至男30女25](https://s.weibo.com/weibo?q=%E5%A4%9A%E5%9C%B0%E5%8C%BB%E4%BF%9D%E7%BC%B4%E8%B4%B9%E5%B9%B4%E9%99%90%E5%BB%B6%E8%87%B3%E7%94%B730%E5%A5%B325) — 19万 · 热
48. [苏梅岛](https://s.weibo.com/weibo?q=%E8%8B%8F%E6%A2%85%E5%B2%9B) — 18.9万 · 热
49. [李乃文在暗示谁](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E4%B9%83%E6%96%87%E5%9C%A8%E6%9A%97%E7%A4%BA%E8%B0%81%23) — 18.8万 · 热
50. [三个月减四十斤考上却不快乐](https://s.weibo.com/weibo?q=%E4%B8%89%E4%B8%AA%E6%9C%88%E5%87%8F%E5%9B%9B%E5%8D%81%E6%96%A4%E8%80%83%E4%B8%8A%E5%8D%B4%E4%B8%8D%E5%BF%AB%E4%B9%90) — 18.7万

### 抖音

1. [周雨两次摔拍出言不逊遭禁赛](https://www.douyin.com/search/%E5%91%A8%E9%9B%A8%E4%B8%A4%E6%AC%A1%E6%91%94%E6%8B%8D%E5%87%BA%E8%A8%80%E4%B8%8D%E9%80%8A%E9%81%AD%E7%A6%81%E8%B5%9B) — 1205.9万
2. [星舰第16次试飞实现双级回收](https://www.douyin.com/search/%E6%98%9F%E8%88%B0%E7%AC%AC16%E6%AC%A1%E8%AF%95%E9%A3%9E%E5%AE%9E%E7%8E%B0%E5%8F%8C%E7%BA%A7%E5%9B%9E%E6%94%B6) — 1190.2万
3. [徐刘蔚严重违纪违法被双开](https://www.douyin.com/search/%E5%BE%90%E5%88%98%E8%94%9A%E4%B8%A5%E9%87%8D%E8%BF%9D%E7%BA%AA%E8%BF%9D%E6%B3%95%E8%A2%AB%E5%8F%8C%E5%BC%80) — 1171.1万
4. [美国著名演员伊斯特伍德去世](https://www.douyin.com/search/%E7%BE%8E%E5%9B%BD%E8%91%97%E5%90%8D%E6%BC%94%E5%91%98%E4%BC%8A%E6%96%AF%E7%89%B9%E4%BC%8D%E5%BE%B7%E5%8E%BB%E4%B8%96) — 1171万
5. [雪假带热北方多地冬季旅游](https://www.douyin.com/search/%E9%9B%AA%E5%81%87%E5%B8%A6%E7%83%AD%E5%8C%97%E6%96%B9%E5%A4%9A%E5%9C%B0%E5%86%AC%E5%AD%A3%E6%97%85%E6%B8%B8) — 1151.7万
6. [浏阳烟花厂爆炸事故更多细节披露](https://www.douyin.com/search/%E6%B5%8F%E9%98%B3%E7%83%9F%E8%8A%B1%E5%8E%82%E7%88%86%E7%82%B8%E4%BA%8B%E6%95%85%E6%9B%B4%E5%A4%9A%E7%BB%86%E8%8A%82%E6%8A%AB%E9%9C%B2) — 1140万
7. [京东决定向追觅科技注资](https://www.douyin.com/search/%E4%BA%AC%E4%B8%9C%E5%86%B3%E5%AE%9A%E5%90%91%E8%BF%BD%E8%A7%85%E7%A7%91%E6%8A%80%E6%B3%A8%E8%B5%84) — 1135.3万
8. [中国制造进阶记](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E5%88%B6%E9%80%A0%E8%BF%9B%E9%98%B6%E8%AE%B0) — 1133.7万
9. [浏阳烟花厂爆炸事故调查报告发布](https://www.douyin.com/search/%E6%B5%8F%E9%98%B3%E7%83%9F%E8%8A%B1%E5%8E%82%E7%88%86%E7%82%B8%E4%BA%8B%E6%95%85%E8%B0%83%E6%9F%A5%E6%8A%A5%E5%91%8A%E5%8F%91%E5%B8%83) — 1132.7万
10. [NBA新球队落户拉斯维加斯](https://www.douyin.com/search/NBA%E6%96%B0%E7%90%83%E9%98%9F%E8%90%BD%E6%88%B7%E6%8B%89%E6%96%AF%E7%BB%B4%E5%8A%A0%E6%96%AF) — 1126.2万
11. [耐克终止与杜兰特合作](https://www.douyin.com/search/%E8%80%90%E5%85%8B%E7%BB%88%E6%AD%A2%E4%B8%8E%E6%9D%9C%E5%85%B0%E7%89%B9%E5%90%88%E4%BD%9C) — 1109万
12. [Coke杯参赛选手公布](https://www.douyin.com/search/Coke%E6%9D%AF%E5%8F%82%E8%B5%9B%E9%80%89%E6%89%8B%E5%85%AC%E5%B8%83) — 1059.6万
13. [星舰第16次试飞发射成功](https://www.douyin.com/search/%E6%98%9F%E8%88%B0%E7%AC%AC16%E6%AC%A1%E8%AF%95%E9%A3%9E%E5%8F%91%E5%B0%84%E6%88%90%E5%8A%9F) — 1051.5万
14. [武切维奇被捕如何影响局势](https://www.douyin.com/search/%E6%AD%A6%E5%88%87%E7%BB%B4%E5%A5%87%E8%A2%AB%E6%8D%95%E5%A6%82%E4%BD%95%E5%BD%B1%E5%93%8D%E5%B1%80%E5%8A%BF) — 1051.3万
15. [谁懂这一口冬至汤圆的含金量](https://www.douyin.com/search/%E8%B0%81%E6%87%82%E8%BF%99%E4%B8%80%E5%8F%A3%E5%86%AC%E8%87%B3%E6%B1%A4%E5%9C%86%E7%9A%84%E5%90%AB%E9%87%91%E9%87%8F) — 949万
16. [杨瀚森复出砍4分2篮板2助攻](https://www.douyin.com/search/%E6%9D%A8%E7%80%9A%E6%A3%AE%E5%A4%8D%E5%87%BA%E7%A0%8D4%E5%88%862%E7%AF%AE%E6%9D%BF2%E5%8A%A9%E6%94%BB) — 940.7万
17. [纽约市长携保镖乘地铁出行](https://www.douyin.com/search/%E7%BA%BD%E7%BA%A6%E5%B8%82%E9%95%BF%E6%90%BA%E4%BF%9D%E9%95%96%E4%B9%98%E5%9C%B0%E9%93%81%E5%87%BA%E8%A1%8C) — 939.9万
18. [马拉多纳死亡案宣判](https://www.douyin.com/search/%E9%A9%AC%E6%8B%89%E5%A4%9A%E7%BA%B3%E6%AD%BB%E4%BA%A1%E6%A1%88%E5%AE%A3%E5%88%A4) — 939.6万
19. [VCTCN启点赛抽签结果出炉](https://www.douyin.com/search/VCTCN%E5%90%AF%E7%82%B9%E8%B5%9B%E6%8A%BD%E7%AD%BE%E7%BB%93%E6%9E%9C%E5%87%BA%E7%82%89) — 938.5万
20. [蒯曼战胜郭芮辰晋级决赛](https://www.douyin.com/search/%E8%92%AF%E6%9B%BC%E6%88%98%E8%83%9C%E9%83%AD%E8%8A%AE%E8%BE%B0%E6%99%8B%E7%BA%A7%E5%86%B3%E8%B5%9B) — 937.4万
21. [喜羊羊与灰太狼的年终回信](https://www.douyin.com/search/%E5%96%9C%E7%BE%8A%E7%BE%8A%E4%B8%8E%E7%81%B0%E5%A4%AA%E7%8B%BC%E7%9A%84%E5%B9%B4%E7%BB%88%E5%9B%9E%E4%BF%A1) — 936万
22. [在合唱之夜感受中国和声](https://www.douyin.com/search/%E5%9C%A8%E5%90%88%E5%94%B1%E4%B9%8B%E5%A4%9C%E6%84%9F%E5%8F%97%E4%B8%AD%E5%9B%BD%E5%92%8C%E5%A3%B0) — 930.5万
23. [2026无畏之夜](https://www.douyin.com/search/2026%E6%97%A0%E7%95%8F%E4%B9%8B%E5%A4%9C) — 930.2万
24. [金饰克价跌破1100元](https://www.douyin.com/search/%E9%87%91%E9%A5%B0%E5%85%8B%E4%BB%B7%E8%B7%8C%E7%A0%B41100%E5%85%83) — 928.2万
25. [哈尔滨火锅店租期未到遭商场强拆](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E7%81%AB%E9%94%85%E5%BA%97%E7%A7%9F%E6%9C%9F%E6%9C%AA%E5%88%B0%E9%81%AD%E5%95%86%E5%9C%BA%E5%BC%BA%E6%8B%86) — 927万
26. [抖王杯生死战鹤止朱雀对决](https://www.douyin.com/search/%E6%8A%96%E7%8E%8B%E6%9D%AF%E7%94%9F%E6%AD%BB%E6%88%98%E9%B9%A4%E6%AD%A2%E6%9C%B1%E9%9B%80%E5%AF%B9%E5%86%B3) — 927万
27. [远航Y6方向盘加热被指另收费](https://www.douyin.com/search/%E8%BF%9C%E8%88%AAY6%E6%96%B9%E5%90%91%E7%9B%98%E5%8A%A0%E7%83%AD%E8%A2%AB%E6%8C%87%E5%8F%A6%E6%94%B6%E8%B4%B9) — 925.1万
28. [鸣潮新联邦上线](https://www.douyin.com/search/%E9%B8%A3%E6%BD%AE%E6%96%B0%E8%81%94%E9%82%A6%E4%B8%8A%E7%BA%BF) — 918.1万
29. [豹纹水饺在冬至拿到了大结果](https://www.douyin.com/search/%E8%B1%B9%E7%BA%B9%E6%B0%B4%E9%A5%BA%E5%9C%A8%E5%86%AC%E8%87%B3%E6%8B%BF%E5%88%B0%E4%BA%86%E5%A4%A7%E7%BB%93%E6%9E%9C) — 917.9万
30. [冬至饺子版本又更新了](https://www.douyin.com/search/%E5%86%AC%E8%87%B3%E9%A5%BA%E5%AD%90%E7%89%88%E6%9C%AC%E5%8F%88%E6%9B%B4%E6%96%B0%E4%BA%86) — 917万
31. [2026生活自有篇章](https://www.douyin.com/search/2026%E7%94%9F%E6%B4%BB%E8%87%AA%E6%9C%89%E7%AF%87%E7%AB%A0) — 914.1万
32. [2026敬每一个认真生活的你](https://www.douyin.com/search/2026%E6%95%AC%E6%AF%8F%E4%B8%80%E4%B8%AA%E8%AE%A4%E7%9C%9F%E7%94%9F%E6%B4%BB%E7%9A%84%E4%BD%A0) — 914.1万
33. [新聊斋倒反天罡人拿捏神仙](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E5%80%92%E5%8F%8D%E5%A4%A9%E7%BD%A1%E4%BA%BA%E6%8B%BF%E6%8D%8F%E7%A5%9E%E4%BB%99) — 912.8万
34. [新规落地后上海网约车现状如何](https://www.douyin.com/search/%E6%96%B0%E8%A7%84%E8%90%BD%E5%9C%B0%E5%90%8E%E4%B8%8A%E6%B5%B7%E7%BD%91%E7%BA%A6%E8%BD%A6%E7%8E%B0%E7%8A%B6%E5%A6%82%E4%BD%95) — 908.2万
35. [你不买别摸我的霉豆腐](https://www.douyin.com/search/%E4%BD%A0%E4%B8%8D%E4%B9%B0%E5%88%AB%E6%91%B8%E6%88%91%E7%9A%84%E9%9C%89%E8%B1%86%E8%85%90) — 902万
36. [当我把毛茸茸融入韩系穿搭](https://www.douyin.com/search/%E5%BD%93%E6%88%91%E6%8A%8A%E6%AF%9B%E8%8C%B8%E8%8C%B8%E8%9E%8D%E5%85%A5%E9%9F%A9%E7%B3%BB%E7%A9%BF%E6%90%AD) — 898.4万
37. [一条小团团版葬爱家族](https://www.douyin.com/search/%E4%B8%80%E6%9D%A1%E5%B0%8F%E5%9B%A2%E5%9B%A2%E7%89%88%E8%91%AC%E7%88%B1%E5%AE%B6%E6%97%8F) — 896.1万
38. [自永高速拆迁款引讨论](https://www.douyin.com/search/%E8%87%AA%E6%B0%B8%E9%AB%98%E9%80%9F%E6%8B%86%E8%BF%81%E6%AC%BE%E5%BC%95%E8%AE%A8%E8%AE%BA) — 889.3万
39. [展示我的韩系跨年穿搭](https://www.douyin.com/search/%E5%B1%95%E7%A4%BA%E6%88%91%E7%9A%84%E9%9F%A9%E7%B3%BB%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) — 888.5万
40. [尾奏迎来最权威的年度总结](https://www.douyin.com/search/%E5%B0%BE%E5%A5%8F%E8%BF%8E%E6%9D%A5%E6%9C%80%E6%9D%83%E5%A8%81%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%80%BB%E7%BB%93) — 885.3万
41. [一起开冬至饺子盲盒](https://www.douyin.com/search/%E4%B8%80%E8%B5%B7%E5%BC%80%E5%86%AC%E8%87%B3%E9%A5%BA%E5%AD%90%E7%9B%B2%E7%9B%92) — 877.6万
42. [杨幂大同旅行随手拍](https://www.douyin.com/search/%E6%9D%A8%E5%B9%82%E5%A4%A7%E5%90%8C%E6%97%85%E8%A1%8C%E9%9A%8F%E6%89%8B%E6%8B%8D) — 877.1万
43. [过了冬至白天就一天比一天长了](https://www.douyin.com/search/%E8%BF%87%E4%BA%86%E5%86%AC%E8%87%B3%E7%99%BD%E5%A4%A9%E5%B0%B1%E4%B8%80%E5%A4%A9%E6%AF%94%E4%B8%80%E5%A4%A9%E9%95%BF%E4%BA%86) — 864.5万
44. [黄蜂107:96战胜76人](https://www.douyin.com/search/%E9%BB%84%E8%9C%82107:96%E6%88%98%E8%83%9C76%E4%BA%BA) — 853.3万
45. [抖音博主去巴西体验黄金矿工](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E5%8D%9A%E4%B8%BB%E5%8E%BB%E5%B7%B4%E8%A5%BF%E4%BD%93%E9%AA%8C%E9%BB%84%E9%87%91%E7%9F%BF%E5%B7%A5) — 853.1万
46. [新聊斋互为软肋也是铠甲](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E4%BA%92%E4%B8%BA%E8%BD%AF%E8%82%8B%E4%B9%9F%E6%98%AF%E9%93%A0%E7%94%B2) — 848.6万
47. [晚安神将府队火影阵营赛夺冠](https://www.douyin.com/search/%E6%99%9A%E5%AE%89%E7%A5%9E%E5%B0%86%E5%BA%9C%E9%98%9F%E7%81%AB%E5%BD%B1%E9%98%B5%E8%90%A5%E8%B5%9B%E5%A4%BA%E5%86%A0) — 831.7万
48. [秋冬轻奢高质感穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E8%BD%BB%E5%A5%A2%E9%AB%98%E8%B4%A8%E6%84%9F%E7%A9%BF%E6%90%AD) — 815.1万
49. [我给喜羊羊与灰太狼做了新春视频](https://www.douyin.com/search/%E6%88%91%E7%BB%99%E5%96%9C%E7%BE%8A%E7%BE%8A%E4%B8%8E%E7%81%B0%E5%A4%AA%E7%8B%BC%E5%81%9A%E4%BA%86%E6%96%B0%E6%98%A5%E8%A7%86%E9%A2%91) — 803万
50. [跨年夜神图就这样美美预制](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E5%A4%9C%E7%A5%9E%E5%9B%BE%E5%B0%B1%E8%BF%99%E6%A0%B7%E7%BE%8E%E7%BE%8E%E9%A2%84%E5%88%B6) — 802.5万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-23.md)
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
