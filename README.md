# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-06 07:28**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [跟妈妈同住一个月听见衰老](https://s.weibo.com/weibo?q=%E8%B7%9F%E5%A6%88%E5%A6%88%E5%90%8C%E4%BD%8F%E4%B8%80%E4%B8%AA%E6%9C%88%E5%90%AC%E8%A7%81%E8%A1%B0%E8%80%81) — 86.1万 · 热
2. [沈海高速吉坑隧道火情处置最新通报](https://s.weibo.com/weibo?q=%23%E6%B2%88%E6%B5%B7%E9%AB%98%E9%80%9F%E5%90%89%E5%9D%91%E9%9A%A7%E9%81%93%E7%81%AB%E6%83%85%E5%A4%84%E7%BD%AE%E6%9C%80%E6%96%B0%E9%80%9A%E6%8A%A5%23) — 64.2万
3. [天问二号首次成功开展小行星采样](https://s.weibo.com/weibo?q=%23%E5%A4%A9%E9%97%AE%E4%BA%8C%E5%8F%B7%E9%A6%96%E6%AC%A1%E6%88%90%E5%8A%9F%E5%BC%80%E5%B1%95%E5%B0%8F%E8%A1%8C%E6%98%9F%E9%87%87%E6%A0%B7%23) — 49.2万
4. [PEL白小纯被指背后说坏话](https://s.weibo.com/weibo?q=%23PEL%E7%99%BD%E5%B0%8F%E7%BA%AF%E8%A2%AB%E6%8C%87%E8%83%8C%E5%90%8E%E8%AF%B4%E5%9D%8F%E8%AF%9D%23) — 44.8万
5. [高铁时速400公里时代要来了](https://s.weibo.com/weibo?q=%23%E9%AB%98%E9%93%81%E6%97%B6%E9%80%9F400%E5%85%AC%E9%87%8C%E6%97%B6%E4%BB%A3%E8%A6%81%E6%9D%A5%E4%BA%86%23) — 40.8万
6. [王楚然尖叫之夜内场最忙的人](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%86%85%E5%9C%BA%E6%9C%80%E5%BF%99%E7%9A%84%E4%BA%BA%23) — 40.6万 · 新
7. [白鹿反戴皇冠](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E5%8F%8D%E6%88%B4%E7%9A%87%E5%86%A0%23) — 38.7万 · 热
8. [沈腾站起来帮成毅解围](https://s.weibo.com/weibo?q=%23%E6%B2%88%E8%85%BE%E7%AB%99%E8%B5%B7%E6%9D%A5%E5%B8%AE%E6%88%90%E6%AF%85%E8%A7%A3%E5%9B%B4%23) — 29.5万 · 新
9. [逐玉年度剧王](https://s.weibo.com/weibo?q=%E9%80%90%E7%8E%89%E5%B9%B4%E5%BA%A6%E5%89%A7%E7%8E%8B) — 25.5万 · 沸
10. [沈海高速隧道事故已致26人死亡](https://s.weibo.com/weibo?q=%23%E6%B2%88%E6%B5%B7%E9%AB%98%E9%80%9F%E9%9A%A7%E9%81%93%E4%BA%8B%E6%95%85%E5%B7%B2%E8%87%B426%E4%BA%BA%E6%AD%BB%E4%BA%A1%23) — 25.5万 · 新
11. [币圈继续崩盘](https://s.weibo.com/weibo?q=%23%E5%B8%81%E5%9C%88%E7%BB%A7%E7%BB%AD%E5%B4%A9%E7%9B%98%23) — 18.7万 · 新
12. [又有3550枚BTC被激活](https://s.weibo.com/weibo?q=%23%E5%8F%88%E6%9C%893550%E6%9E%9ABTC%E8%A2%AB%E6%BF%80%E6%B4%BB%23) — 17.2万
13. [终于懂了亲人离世是一辈子的潮湿](https://s.weibo.com/weibo?q=%E7%BB%88%E4%BA%8E%E6%87%82%E4%BA%86%E4%BA%B2%E4%BA%BA%E7%A6%BB%E4%B8%96%E6%98%AF%E4%B8%80%E8%BE%88%E5%AD%90%E7%9A%84%E6%BD%AE%E6%B9%BF) — 16万
14. [曝江疏影结婚了](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%B1%9F%E7%96%8F%E5%BD%B1%E7%BB%93%E5%A9%9A%E4%BA%86%23) — 15.9万 · 热
15. [陆毅女儿出道首秀](https://s.weibo.com/weibo?q=%23%E9%99%86%E6%AF%85%E5%A5%B3%E5%84%BF%E5%87%BA%E9%81%93%E9%A6%96%E7%A7%80%23) — 15.5万 · 新
16. [白鹿裙子被沈腾椅子压住了](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E8%A3%99%E5%AD%90%E8%A2%AB%E6%B2%88%E8%85%BE%E6%A4%85%E5%AD%90%E5%8E%8B%E4%BD%8F%E4%BA%86%23) — 15.1万 · 热
17. [赵丽颖 浪琴](https://s.weibo.com/weibo?q=%E8%B5%B5%E4%B8%BD%E9%A2%96+%E6%B5%AA%E7%90%B4) — 14.8万
18. [逐玉散场后拍合照](https://s.weibo.com/weibo?q=%23%E9%80%90%E7%8E%89%E6%95%A3%E5%9C%BA%E5%90%8E%E6%8B%8D%E5%90%88%E7%85%A7%23) — 14.7万 · 新
19. [疑似港男怒吼内地酒店前台职员](https://s.weibo.com/weibo?q=%E7%96%91%E4%BC%BC%E6%B8%AF%E7%94%B7%E6%80%92%E5%90%BC%E5%86%85%E5%9C%B0%E9%85%92%E5%BA%97%E5%89%8D%E5%8F%B0%E8%81%8C%E5%91%98) — 14.3万 · 新
20. [年入百万老公月给两万](https://s.weibo.com/weibo?q=%E5%B9%B4%E5%85%A5%E7%99%BE%E4%B8%87%E8%80%81%E5%85%AC%E6%9C%88%E7%BB%99%E4%B8%A4%E4%B8%87) — 13.8万 · 热
21. [曼联比赛因球迷围堵大巴延期](https://s.weibo.com/weibo?q=%E6%9B%BC%E8%81%94%E6%AF%94%E8%B5%9B%E5%9B%A0%E7%90%83%E8%BF%B7%E5%9B%B4%E5%A0%B5%E5%A4%A7%E5%B7%B4%E5%BB%B6%E6%9C%9F) — 13.7万
22. [青稚粉丝质疑天霸假赛](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E7%B2%89%E4%B8%9D%E8%B4%A8%E7%96%91%E5%A4%A9%E9%9C%B8%E5%81%87%E8%B5%9B%23) — 13.5万 · 新
23. [肖战不参加单视频平台活动好几年了](https://s.weibo.com/weibo?q=%23%E8%82%96%E6%88%98%E4%B8%8D%E5%8F%82%E5%8A%A0%E5%8D%95%E8%A7%86%E9%A2%91%E5%B9%B3%E5%8F%B0%E6%B4%BB%E5%8A%A8%E5%A5%BD%E5%87%A0%E5%B9%B4%E4%BA%86%23) — 13.4万 · 新
24. [田曦薇李一桐同桌零互动](https://s.weibo.com/weibo?q=%23%E7%94%B0%E6%9B%A6%E8%96%87%E6%9D%8E%E4%B8%80%E6%A1%90%E5%90%8C%E6%A1%8C%E9%9B%B6%E4%BA%92%E5%8A%A8%23) — 13.4万 · 热
25. [胡歌找侯明昊要to签](https://s.weibo.com/weibo?q=%23%E8%83%A1%E6%AD%8C%E6%89%BE%E4%BE%AF%E6%98%8E%E6%98%8A%E8%A6%81to%E7%AD%BE%23) — 13.4万
26. [吴奇隆拉着成毅的手热聊](https://s.weibo.com/weibo?q=%23%E5%90%B4%E5%A5%87%E9%9A%86%E6%8B%89%E7%9D%80%E6%88%90%E6%AF%85%E7%9A%84%E6%89%8B%E7%83%AD%E8%81%8A%23) — 13.4万 · 新
27. [曼联vs考文垂](https://s.weibo.com/weibo?q=%23%E6%9B%BC%E8%81%94vs%E8%80%83%E6%96%87%E5%9E%82%23) — 13.4万
28. [杨紫年度演员](https://s.weibo.com/weibo?q=%E6%9D%A8%E7%B4%AB%E5%B9%B4%E5%BA%A6%E6%BC%94%E5%91%98) — 13.4万 · 综艺
29. [白小纯放话喊亲友团谴责青稚](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%94%BE%E8%AF%9D%E5%96%8A%E4%BA%B2%E5%8F%8B%E5%9B%A2%E8%B0%B4%E8%B4%A3%E9%9D%92%E7%A8%9A) — 13.4万
30. [亲戚连送四五箱甜饮料给孩子](https://s.weibo.com/weibo?q=%E4%BA%B2%E6%88%9A%E8%BF%9E%E9%80%81%E5%9B%9B%E4%BA%94%E7%AE%B1%E7%94%9C%E9%A5%AE%E6%96%99%E7%BB%99%E5%AD%A9%E5%AD%90) — 13.4万
31. [独居女性停电先看邻居WiFi](https://s.weibo.com/weibo?q=%E7%8B%AC%E5%B1%85%E5%A5%B3%E6%80%A7%E5%81%9C%E7%94%B5%E5%85%88%E7%9C%8B%E9%82%BB%E5%B1%85WiFi) — 13.3万
32. [纯稚](https://s.weibo.com/weibo?q=%E7%BA%AF%E7%A8%9A) — 13.3万
33. [最帅保洁大叔再就业](https://s.weibo.com/weibo?q=%23%E6%9C%80%E5%B8%85%E4%BF%9D%E6%B4%81%E5%A4%A7%E5%8F%94%E5%86%8D%E5%B0%B1%E4%B8%9A%23) — 13.3万
34. [王楚然不让丞磊晃椅子](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E4%B8%8D%E8%AE%A9%E4%B8%9E%E7%A3%8A%E6%99%83%E6%A4%85%E5%AD%90%23) — 13.3万 · 盛典
35. [田曦薇尖叫女演员](https://s.weibo.com/weibo?q=%23%E7%94%B0%E6%9B%A6%E8%96%87%E5%B0%96%E5%8F%AB%E5%A5%B3%E6%BC%94%E5%91%98%23) — 13.3万 · 盛典
36. [九尾自曝与LGD签对赌协议](https://s.weibo.com/weibo?q=%23%E4%B9%9D%E5%B0%BE%E8%87%AA%E6%9B%9D%E4%B8%8ELGD%E7%AD%BE%E5%AF%B9%E8%B5%8C%E5%8D%8F%E8%AE%AE%23) — 13.3万 · 新
37. [张展硕再破亚洲纪录](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E5%B1%95%E7%A1%95%E5%86%8D%E7%A0%B4%E4%BA%9A%E6%B4%B2%E7%BA%AA%E5%BD%95%23) — 13.3万
38. [家里恶臭瘦十几斤竟因楼上私改管道](https://s.weibo.com/weibo?q=%23%E5%AE%B6%E9%87%8C%E6%81%B6%E8%87%AD%E7%98%A6%E5%8D%81%E5%87%A0%E6%96%A4%E7%AB%9F%E5%9B%A0%E6%A5%BC%E4%B8%8A%E7%A7%81%E6%94%B9%E7%AE%A1%E9%81%93%23) — 13.3万 · 新
39. [李小龙晒央视鸿蒙星光盛典直播设备](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E5%B0%8F%E9%BE%99%E6%99%92%E5%A4%AE%E8%A7%86%E9%B8%BF%E8%92%99%E6%98%9F%E5%85%89%E7%9B%9B%E5%85%B8%E7%9B%B4%E6%92%AD%E8%AE%BE%E5%A4%87%23) — 13.3万
40. [抑郁症病人的大脑到底发生了什么](https://s.weibo.com/weibo?q=%23%E6%8A%91%E9%83%81%E7%97%87%E7%97%85%E4%BA%BA%E7%9A%84%E5%A4%A7%E8%84%91%E5%88%B0%E5%BA%95%E5%8F%91%E7%94%9F%E4%BA%86%E4%BB%80%E4%B9%88%23) — 13.3万
41. [刘宇宁直播](https://s.weibo.com/weibo?q=%E5%88%98%E5%AE%87%E5%AE%81%E7%9B%B4%E6%92%AD) — 13.3万
42. [金宣虎高允真挽手飞吻](https://s.weibo.com/weibo?q=%23%E9%87%91%E5%AE%A3%E8%99%8E%E9%AB%98%E5%85%81%E7%9C%9F%E6%8C%BD%E6%89%8B%E9%A3%9E%E5%90%BB%23) — 13.3万
43. [妈假装手术要钱儿子说不能吃苦](https://s.weibo.com/weibo?q=%E5%A6%88%E5%81%87%E8%A3%85%E6%89%8B%E6%9C%AF%E8%A6%81%E9%92%B1%E5%84%BF%E5%AD%90%E8%AF%B4%E4%B8%8D%E8%83%BD%E5%90%83%E8%8B%A6) — 13.3万
44. [薛之谦单年体育场巡演破百场全球第一人](https://s.weibo.com/weibo?q=%E8%96%9B%E4%B9%8B%E8%B0%A6%E5%8D%95%E5%B9%B4%E4%BD%93%E8%82%B2%E5%9C%BA%E5%B7%A1%E6%BC%94%E7%A0%B4%E7%99%BE%E5%9C%BA%E5%85%A8%E7%90%83%E7%AC%AC%E4%B8%80%E4%BA%BA) — 13.3万 · 演出
45. [曼联大巴3次尝试突围](https://s.weibo.com/weibo?q=%23%E6%9B%BC%E8%81%94%E5%A4%A7%E5%B7%B43%E6%AC%A1%E5%B0%9D%E8%AF%95%E7%AA%81%E5%9B%B4%23) — 13.3万 · 新
46. [OpenAI Anthropic](https://s.weibo.com/weibo?q=OpenAI+Anthropic) — 13.3万 · 新
47. [华为Mate90巨炮成新一代追星神器](https://s.weibo.com/weibo?q=%23%E5%8D%8E%E4%B8%BAMate90%E5%B7%A8%E7%82%AE%E6%88%90%E6%96%B0%E4%B8%80%E4%BB%A3%E8%BF%BD%E6%98%9F%E7%A5%9E%E5%99%A8%23) — 13.3万
48. [尖叫之夜](https://s.weibo.com/weibo?q=%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C) — 13.3万 · 盛典
49. [一直以为抑郁症是心理问题](https://s.weibo.com/weibo?q=%23%E4%B8%80%E7%9B%B4%E4%BB%A5%E4%B8%BA%E6%8A%91%E9%83%81%E7%97%87%E6%98%AF%E5%BF%83%E7%90%86%E9%97%AE%E9%A2%98%23) — 13.3万 · 新
50. [加班一周陪老婆旅游他提离婚](https://s.weibo.com/weibo?q=%E5%8A%A0%E7%8F%AD%E4%B8%80%E5%91%A8%E9%99%AA%E8%80%81%E5%A9%86%E6%97%85%E6%B8%B8%E4%BB%96%E6%8F%90%E7%A6%BB%E5%A9%9A) — 13.3万

### 抖音

1. [陈伯血战到底杯决赛之夜](https://www.douyin.com/search/%E9%99%88%E4%BC%AF%E8%A1%80%E6%88%98%E5%88%B0%E5%BA%95%E6%9D%AF%E5%86%B3%E8%B5%9B%E4%B9%8B%E5%A4%9C) — 1210.9万
2. [冷都女妆容的韩系御姐味拉满了](https://www.douyin.com/search/%E5%86%B7%E9%83%BD%E5%A5%B3%E5%A6%86%E5%AE%B9%E7%9A%84%E9%9F%A9%E7%B3%BB%E5%BE%A1%E5%A7%90%E5%91%B3%E6%8B%89%E6%BB%A1%E4%BA%86) — 1196.4万
3. [天问二号首次成功开展小行星采样](https://www.douyin.com/search/%E5%A4%A9%E9%97%AE%E4%BA%8C%E5%8F%B7%E9%A6%96%E6%AC%A1%E6%88%90%E5%8A%9F%E5%BC%80%E5%B1%95%E5%B0%8F%E8%A1%8C%E6%98%9F%E9%87%87%E6%A0%B7) — 1175.9万
4. [隧道内起火应该怎么办](https://www.douyin.com/search/%E9%9A%A7%E9%81%93%E5%86%85%E8%B5%B7%E7%81%AB%E5%BA%94%E8%AF%A5%E6%80%8E%E4%B9%88%E5%8A%9E) — 1156.4万
5. [英法发表联合声明否认网传通话](https://www.douyin.com/search/%E8%8B%B1%E6%B3%95%E5%8F%91%E8%A1%A8%E8%81%94%E5%90%88%E5%A3%B0%E6%98%8E%E5%90%A6%E8%AE%A4%E7%BD%91%E4%BC%A0%E9%80%9A%E8%AF%9D) — 1078.8万
6. [中国海警正告菲方停止挑衅滋事](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E6%B5%B7%E8%AD%A6%E6%AD%A3%E5%91%8A%E8%8F%B2%E6%96%B9%E5%81%9C%E6%AD%A2%E6%8C%91%E8%A1%85%E6%BB%8B%E4%BA%8B) — 1064.8万
7. [湘潭夺冠球迷第二现场狂欢](https://www.douyin.com/search/%E6%B9%98%E6%BD%AD%E5%A4%BA%E5%86%A0%E7%90%83%E8%BF%B7%E7%AC%AC%E4%BA%8C%E7%8E%B0%E5%9C%BA%E7%8B%82%E6%AC%A2) — 1048.1万
8. [听说峨眉弟子的武器是发簪](https://www.douyin.com/search/%E5%90%AC%E8%AF%B4%E5%B3%A8%E7%9C%89%E5%BC%9F%E5%AD%90%E7%9A%84%E6%AD%A6%E5%99%A8%E6%98%AF%E5%8F%91%E7%B0%AA) — 1043.5万
9. [魏祥鑫入选欧塞尔一线队大名单](https://www.douyin.com/search/%E9%AD%8F%E7%A5%A5%E9%91%AB%E5%85%A5%E9%80%89%E6%AC%A7%E5%A1%9E%E5%B0%94%E4%B8%80%E7%BA%BF%E9%98%9F%E5%A4%A7%E5%90%8D%E5%8D%95) — 952.1万
10. [火旺动画开播](https://www.douyin.com/search/%E7%81%AB%E6%97%BA%E5%8A%A8%E7%94%BB%E5%BC%80%E6%92%AD) — 941.4万
11. [我不是戏神黄昏社闯入尖叫红毯](https://www.douyin.com/search/%E6%88%91%E4%B8%8D%E6%98%AF%E6%88%8F%E7%A5%9E%E9%BB%84%E6%98%8F%E7%A4%BE%E9%97%AF%E5%85%A5%E5%B0%96%E5%8F%AB%E7%BA%A2%E6%AF%AF) — 936.9万
12. [东北没有让人失望的冬天](https://www.douyin.com/search/%E4%B8%9C%E5%8C%97%E6%B2%A1%E6%9C%89%E8%AE%A9%E4%BA%BA%E5%A4%B1%E6%9C%9B%E7%9A%84%E5%86%AC%E5%A4%A9) — 921.1万
13. [逆战未来灵笼联动给到夯](https://www.douyin.com/search/%E9%80%86%E6%88%98%E6%9C%AA%E6%9D%A5%E7%81%B5%E7%AC%BC%E8%81%94%E5%8A%A8%E7%BB%99%E5%88%B0%E5%A4%AF) — 921万
14. [猎鹰跌入生死边缘](https://www.douyin.com/search/%E7%8C%8E%E9%B9%B0%E8%B7%8C%E5%85%A5%E7%94%9F%E6%AD%BB%E8%BE%B9%E7%BC%98) — 919.2万
15. [当心“流感”谣言换马甲](https://www.douyin.com/search/%E5%BD%93%E5%BF%83%E2%80%9C%E6%B5%81%E6%84%9F%E2%80%9D%E8%B0%A3%E8%A8%80%E6%8D%A2%E9%A9%AC%E7%94%B2) — 913.8万
16. [王楚然丞磊成何体统超强售后](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E7%84%B6%E4%B8%9E%E7%A3%8A%E6%88%90%E4%BD%95%E4%BD%93%E7%BB%9F%E8%B6%85%E5%BC%BA%E5%94%AE%E5%90%8E) — 911.9万
17. [跟着晓艳老师在抖音学英语](https://www.douyin.com/search/%E8%B7%9F%E7%9D%80%E6%99%93%E8%89%B3%E8%80%81%E5%B8%88%E5%9C%A8%E6%8A%96%E9%9F%B3%E5%AD%A6%E8%8B%B1%E8%AF%AD) — 899.2万
18. [看不出化了妆的伪素颜](https://www.douyin.com/search/%E7%9C%8B%E4%B8%8D%E5%87%BA%E5%8C%96%E4%BA%86%E5%A6%86%E7%9A%84%E4%BC%AA%E7%B4%A0%E9%A2%9C) — 892万
19. [明星工作室都开始叮铃铃了](https://www.douyin.com/search/%E6%98%8E%E6%98%9F%E5%B7%A5%E4%BD%9C%E5%AE%A4%E9%83%BD%E5%BC%80%E5%A7%8B%E5%8F%AE%E9%93%83%E9%93%83%E4%BA%86) — 887.6万
20. [逐玉尖叫之夜年度剧王](https://www.douyin.com/search/%E9%80%90%E7%8E%89%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%B9%B4%E5%BA%A6%E5%89%A7%E7%8E%8B) — 885.5万
21. [湘潭队夺得2026年湘超冠军](https://www.douyin.com/search/%E6%B9%98%E6%BD%AD%E9%98%9F%E5%A4%BA%E5%BE%972026%E5%B9%B4%E6%B9%98%E8%B6%85%E5%86%A0%E5%86%9B) — 884.1万
22. [42岁华人厨师遭围殴后宣告死亡](https://www.douyin.com/search/42%E5%B2%81%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%E9%81%AD%E5%9B%B4%E6%AE%B4%E5%90%8E%E5%AE%A3%E5%91%8A%E6%AD%BB%E4%BA%A1) — 881万
23. [直击尖叫之夜红毯](https://www.douyin.com/search/%E7%9B%B4%E5%87%BB%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E7%BA%A2%E6%AF%AF) — 871.3万
24. [螃蟹舞手势舞挑战](https://www.douyin.com/search/%E8%9E%83%E8%9F%B9%E8%88%9E%E6%89%8B%E5%8A%BF%E8%88%9E%E6%8C%91%E6%88%98) — 825.4万
25. [这是最权威的覆面系变装](https://www.douyin.com/search/%E8%BF%99%E6%98%AF%E6%9C%80%E6%9D%83%E5%A8%81%E7%9A%84%E8%A6%86%E9%9D%A2%E7%B3%BB%E5%8F%98%E8%A3%85) — 825.1万
26. [内娱进入神图单发时代](https://www.douyin.com/search/%E5%86%85%E5%A8%B1%E8%BF%9B%E5%85%A5%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91%E6%97%B6%E4%BB%A3) — 798.6万
27. [白鹿就这样暴力长开](https://www.douyin.com/search/%E7%99%BD%E9%B9%BF%E5%B0%B1%E8%BF%99%E6%A0%B7%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80) — 797.6万
28. [刘晓艳来三角洲教四六级了](https://www.douyin.com/search/%E5%88%98%E6%99%93%E8%89%B3%E6%9D%A5%E4%B8%89%E8%A7%92%E6%B4%B2%E6%95%99%E5%9B%9B%E5%85%AD%E7%BA%A7%E4%BA%86) — 794.1万
29. [尖叫之夜到达穿搭穿出四季感](https://www.douyin.com/search/%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%88%B0%E8%BE%BE%E7%A9%BF%E6%90%AD%E7%A9%BF%E5%87%BA%E5%9B%9B%E5%AD%A3%E6%84%9F) — 784.5万
30. [叮铃铃一响硬照出场](https://www.douyin.com/search/%E5%8F%AE%E9%93%83%E9%93%83%E4%B8%80%E5%93%8D%E7%A1%AC%E7%85%A7%E5%87%BA%E5%9C%BA) — 781万
31. [成毅白色刺绣西装亮相尖叫之夜](https://www.douyin.com/search/%E6%88%90%E6%AF%85%E7%99%BD%E8%89%B2%E5%88%BA%E7%BB%A3%E8%A5%BF%E8%A3%85%E4%BA%AE%E7%9B%B8%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C) — 779.9万
32. [王嘉尔宁波演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E5%AE%81%E6%B3%A2%E6%BC%94%E5%94%B1%E4%BC%9A) — 779.9万
33. [暴力清空这块我没输过](https://www.douyin.com/search/%E6%9A%B4%E5%8A%9B%E6%B8%85%E7%A9%BA%E8%BF%99%E5%9D%97%E6%88%91%E6%B2%A1%E8%BE%93%E8%BF%87) — 779.9万
34. [周杰伦演唱会串烧是谁的青春](https://www.douyin.com/search/%E5%91%A8%E6%9D%B0%E4%BC%A6%E6%BC%94%E5%94%B1%E4%BC%9A%E4%B8%B2%E7%83%A7%E6%98%AF%E8%B0%81%E7%9A%84%E9%9D%92%E6%98%A5) — 779.7万
35. [没天赋的我也在开花](https://www.douyin.com/search/%E6%B2%A1%E5%A4%A9%E8%B5%8B%E7%9A%84%E6%88%91%E4%B9%9F%E5%9C%A8%E5%BC%80%E8%8A%B1) — 779.4万
36. [星期六是蓝色的怎么说呢](https://www.douyin.com/search/%E6%98%9F%E6%9C%9F%E5%85%AD%E6%98%AF%E8%93%9D%E8%89%B2%E7%9A%84%E6%80%8E%E4%B9%88%E8%AF%B4%E5%91%A2) — 778.6万
37. [扮相神似刘亦菲的戏曲姑娘](https://www.douyin.com/search/%E6%89%AE%E7%9B%B8%E7%A5%9E%E4%BC%BC%E5%88%98%E4%BA%A6%E8%8F%B2%E7%9A%84%E6%88%8F%E6%9B%B2%E5%A7%91%E5%A8%98) — 777.2万
38. [ONER北京演唱会](https://www.douyin.com/search/ONER%E5%8C%97%E4%BA%AC%E6%BC%94%E5%94%B1%E4%BC%9A) — 776.6万
39. [敖瑞鹏工作室拿下大结果](https://www.douyin.com/search/%E6%95%96%E7%91%9E%E9%B9%8F%E5%B7%A5%E4%BD%9C%E5%AE%A4%E6%8B%BF%E4%B8%8B%E5%A4%A7%E7%BB%93%E6%9E%9C) — 776.6万
40. [圣诞节美甲可以安排起来了](https://www.douyin.com/search/%E5%9C%A3%E8%AF%9E%E8%8A%82%E7%BE%8E%E7%94%B2%E5%8F%AF%E4%BB%A5%E5%AE%89%E6%8E%92%E8%B5%B7%E6%9D%A5%E4%BA%86) — 776.6万
41. [林树扶贫陈赫豪取七连撤](https://www.douyin.com/search/%E6%9E%97%E6%A0%91%E6%89%B6%E8%B4%AB%E9%99%88%E8%B5%AB%E8%B1%AA%E5%8F%96%E4%B8%83%E8%BF%9E%E6%92%A4) — 775.9万
42. [尖叫之夜首波艺人物料](https://www.douyin.com/search/%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E9%A6%96%E6%B3%A2%E8%89%BA%E4%BA%BA%E7%89%A9%E6%96%99) — 775.4万
43. [山西阳城特色火锅暖到心坎](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E9%98%B3%E5%9F%8E%E7%89%B9%E8%89%B2%E7%81%AB%E9%94%85%E6%9A%96%E5%88%B0%E5%BF%83%E5%9D%8E) — 773.5万
44. [星布谷地游玩体验报告](https://www.douyin.com/search/%E6%98%9F%E5%B8%83%E8%B0%B7%E5%9C%B0%E6%B8%B8%E7%8E%A9%E4%BD%93%E9%AA%8C%E6%8A%A5%E5%91%8A) — 773.2万
45. [一个人孤独的自由](https://www.douyin.com/search/%E4%B8%80%E4%B8%AA%E4%BA%BA%E5%AD%A4%E7%8B%AC%E7%9A%84%E8%87%AA%E7%94%B1) — 773.1万
46. [龙王传说制作方从玄机换成原力](https://www.douyin.com/search/%E9%BE%99%E7%8E%8B%E4%BC%A0%E8%AF%B4%E5%88%B6%E4%BD%9C%E6%96%B9%E4%BB%8E%E7%8E%84%E6%9C%BA%E6%8D%A2%E6%88%90%E5%8E%9F%E5%8A%9B) — 772.5万
47. [给给给苹果糖添麻烦了](https://www.douyin.com/search/%E7%BB%99%E7%BB%99%E7%BB%99%E8%8B%B9%E6%9E%9C%E7%B3%96%E6%B7%BB%E9%BA%BB%E7%83%A6%E4%BA%86) — 772.5万
48. [方圆脸韩系上镜妆](https://www.douyin.com/search/%E6%96%B9%E5%9C%86%E8%84%B8%E9%9F%A9%E7%B3%BB%E4%B8%8A%E9%95%9C%E5%A6%86) — 772.2万
49. [座山雕才是中性风穿搭的神](https://www.douyin.com/search/%E5%BA%A7%E5%B1%B1%E9%9B%95%E6%89%8D%E6%98%AF%E4%B8%AD%E6%80%A7%E9%A3%8E%E7%A9%BF%E6%90%AD%E7%9A%84%E7%A5%9E) — 771.8万
50. [此刻的生活婆婆又出奇葩招](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E5%A9%86%E5%A9%86%E5%8F%88%E5%87%BA%E5%A5%87%E8%91%A9%E6%8B%9B) — 770.1万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-06.md)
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
