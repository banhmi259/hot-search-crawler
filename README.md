# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-16 16:10**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [特朗普突然结束发言说我要走了](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E7%AA%81%E7%84%B6%E7%BB%93%E6%9D%9F%E5%8F%91%E8%A8%80%E8%AF%B4%E6%88%91%E8%A6%81%E8%B5%B0%E4%BA%86%23) — 112.9万
2. [约基奇莫兰特冲突](https://s.weibo.com/weibo?q=%23%E7%BA%A6%E5%9F%BA%E5%A5%87%E8%8E%AB%E5%85%B0%E7%89%B9%E5%86%B2%E7%AA%81%23) — 83.4万 · 新
3. [三个始终有利于为智能技术发展明方向](https://s.weibo.com/weibo?q=%23%E4%B8%89%E4%B8%AA%E5%A7%8B%E7%BB%88%E6%9C%89%E5%88%A9%E4%BA%8E%E4%B8%BA%E6%99%BA%E8%83%BD%E6%8A%80%E6%9C%AF%E5%8F%91%E5%B1%95%E6%98%8E%E6%96%B9%E5%90%91%23) — 65.4万 · 新
4. [新国标充电宝卖到400元](https://s.weibo.com/weibo?q=%23%E6%96%B0%E5%9B%BD%E6%A0%87%E5%85%85%E7%94%B5%E5%AE%9D%E5%8D%96%E5%88%B0400%E5%85%83%23) — 57.4万
5. [中美元首达成重要共识](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E7%BE%8E%E5%85%83%E9%A6%96%E8%BE%BE%E6%88%90%E9%87%8D%E8%A6%81%E5%85%B1%E8%AF%86%23) — 43.4万
6. [穿羽绒服两层比穿多层更暖](https://s.weibo.com/weibo?q=%23%E7%A9%BF%E7%BE%BD%E7%BB%92%E6%9C%8D%E4%B8%A4%E5%B1%82%E6%AF%94%E7%A9%BF%E5%A4%9A%E5%B1%82%E6%9B%B4%E6%9A%96%23) — 42.4万
7. [中美元首晚宴现场](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E7%BE%8E%E5%85%83%E9%A6%96%E6%99%9A%E5%AE%B4%E7%8E%B0%E5%9C%BA%23) — 42.2万 · 新
8. [张家齐把鲁豫说哭了](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E5%AE%B6%E9%BD%90%E6%8A%8A%E9%B2%81%E8%B1%AB%E8%AF%B4%E5%93%AD%E4%BA%86%23) — 41.2万 · 新
9. [贝儿刚出道就官宣跨年晚会](https://s.weibo.com/weibo?q=%23%E8%B4%9D%E5%84%BF%E5%88%9A%E5%87%BA%E9%81%93%E5%B0%B1%E5%AE%98%E5%AE%A3%E8%B7%A8%E5%B9%B4%E6%99%9A%E4%BC%9A%23) — 39.9万 · 新
10. [退出全国统一黑羽绒服群聊](https://s.weibo.com/weibo?q=%23%E9%80%80%E5%87%BA%E5%85%A8%E5%9B%BD%E7%BB%9F%E4%B8%80%E9%BB%91%E7%BE%BD%E7%BB%92%E6%9C%8D%E7%BE%A4%E8%81%8A%23) — 36.2万 · 新
11. [中国农产品进口的G20朋友圈](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E5%86%9C%E4%BA%A7%E5%93%81%E8%BF%9B%E5%8F%A3%E7%9A%84G20%E6%9C%8B%E5%8F%8B%E5%9C%88%23) — 32.5万
12. [国剧盛典红毯](https://s.weibo.com/weibo?q=%E5%9B%BD%E5%89%A7%E7%9B%9B%E5%85%B8%E7%BA%A2%E6%AF%AF) — 30.2万 · 新
13. [复联5下线角色](https://s.weibo.com/weibo?q=%23%E5%A4%8D%E8%81%945%E4%B8%8B%E7%BA%BF%E8%A7%92%E8%89%B2%23) — 29.9万 · 新
14. [美国家犬代孕生下灭绝1万多年恐狼](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%9B%BD%E5%AE%B6%E7%8A%AC%E4%BB%A3%E5%AD%95%E7%94%9F%E4%B8%8B%E7%81%AD%E7%BB%9D1%E4%B8%87%E5%A4%9A%E5%B9%B4%E6%81%90%E7%8B%BC%23) — 29.8万
15. [复联5遭差评](https://s.weibo.com/weibo?q=%23%E5%A4%8D%E8%81%945%E9%81%AD%E5%B7%AE%E8%AF%84%23) — 29.6万 · 电影
16. [博主回应白虎宫百万被当地带走](https://s.weibo.com/weibo?q=%23%E5%8D%9A%E4%B8%BB%E5%9B%9E%E5%BA%94%E7%99%BD%E8%99%8E%E5%AE%AB%E7%99%BE%E4%B8%87%E8%A2%AB%E5%BD%93%E5%9C%B0%E5%B8%A6%E8%B5%B0%23) — 29.5万 · 新
17. [老人帮继子还债80万后立遗嘱给亲生女](https://s.weibo.com/weibo?q=%23%E8%80%81%E4%BA%BA%E5%B8%AE%E7%BB%A7%E5%AD%90%E8%BF%98%E5%80%BA80%E4%B8%87%E5%90%8E%E7%AB%8B%E9%81%97%E5%98%B1%E7%BB%99%E4%BA%B2%E7%94%9F%E5%A5%B3%23) — 25.5万
18. [特朗普G20晚宴语出惊人](https://s.weibo.com/weibo?q=%E7%89%B9%E6%9C%97%E6%99%AEG20%E6%99%9A%E5%AE%B4%E8%AF%AD%E5%87%BA%E6%83%8A%E4%BA%BA) — 24.2万
19. [咸鱼飞升](https://s.weibo.com/weibo?q=%E5%92%B8%E9%B1%BC%E9%A3%9E%E5%8D%87) — 24.1万 · 剧集
20. [suk直播ob白小纯抽靶](https://s.weibo.com/weibo?q=%23suk%E7%9B%B4%E6%92%ADob%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%8A%BD%E9%9D%B6%23) — 22.2万
21. [金晨和王楚然同上节目黄景瑜的态度](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%99%A8%E5%92%8C%E7%8E%8B%E6%A5%9A%E7%84%B6%E5%90%8C%E4%B8%8A%E8%8A%82%E7%9B%AE%E9%BB%84%E6%99%AF%E7%91%9C%E7%9A%84%E6%80%81%E5%BA%A6%23) — 21.7万 · 综艺
22. [12306回应铁路小站只停靠1分钟](https://s.weibo.com/weibo?q=%2312306%E5%9B%9E%E5%BA%94%E9%93%81%E8%B7%AF%E5%B0%8F%E7%AB%99%E5%8F%AA%E5%81%9C%E9%9D%A01%E5%88%86%E9%92%9F%23) — 21.6万
23. [金晨现在就出发的口碑](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%99%A8%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%91%E7%9A%84%E5%8F%A3%E7%A2%91%23) — 20.7万 · 新
24. [娜然不和宾客握手霍启山头都大了](https://s.weibo.com/weibo?q=%23%E5%A8%9C%E7%84%B6%E4%B8%8D%E5%92%8C%E5%AE%BE%E5%AE%A2%E6%8F%A1%E6%89%8B%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A4%B4%E9%83%BD%E5%A4%A7%E4%BA%86%23) — 20.6万 · 热
25. [高市早苗G20尴尬之行](https://s.weibo.com/weibo?q=%23%E9%AB%98%E5%B8%82%E6%97%A9%E8%8B%97G20%E5%B0%B4%E5%B0%AC%E4%B9%8B%E8%A1%8C%23) — 20.6万
26. [1米48妈妈带1米72女儿打针被当小孩](https://s.weibo.com/weibo?q=%231%E7%B1%B348%E5%A6%88%E5%A6%88%E5%B8%A61%E7%B1%B372%E5%A5%B3%E5%84%BF%E6%89%93%E9%92%88%E8%A2%AB%E5%BD%93%E5%B0%8F%E5%AD%A9%23) — 20.6万 · 新
27. [AI或让癌症3年内迎来突破](https://s.weibo.com/weibo?q=AI%E6%88%96%E8%AE%A9%E7%99%8C%E7%97%873%E5%B9%B4%E5%86%85%E8%BF%8E%E6%9D%A5%E7%AA%81%E7%A0%B4) — 20.6万
28. [G20](https://s.weibo.com/weibo?q=%23G20%23) — 20.5万
29. [井柏然没有否认有老婆](https://s.weibo.com/weibo?q=%23%E4%BA%95%E6%9F%8F%E7%84%B6%E6%B2%A1%E6%9C%89%E5%90%A6%E8%AE%A4%E6%9C%89%E8%80%81%E5%A9%86%23) — 20.5万 · 热
30. [野猫回应打假赛](https://s.weibo.com/weibo?q=%23%E9%87%8E%E7%8C%AB%E5%9B%9E%E5%BA%94%E6%89%93%E5%81%87%E8%B5%9B%23) — 20.4万 · 新
31. [GPT6.3Astra猜手机密码](https://s.weibo.com/weibo?q=GPT6.3Astra%E7%8C%9C%E6%89%8B%E6%9C%BA%E5%AF%86%E7%A0%81) — 20.4万
32. [白小纯沉默连麦青稚](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%B2%89%E9%BB%98%E8%BF%9E%E9%BA%A6%E9%9D%92%E7%A8%9A) — 20.4万 · 新
33. [贾冰对金晨的称呼](https://s.weibo.com/weibo?q=%23%E8%B4%BE%E5%86%B0%E5%AF%B9%E9%87%91%E6%99%A8%E7%9A%84%E7%A7%B0%E5%91%BC%23) — 20.3万 · 热
34. [A股](https://s.weibo.com/weibo?q=A%E8%82%A1) — 20.3万
35. [月薪一万每天上班不到两小时](https://s.weibo.com/weibo?q=%E6%9C%88%E8%96%AA%E4%B8%80%E4%B8%87%E6%AF%8F%E5%A4%A9%E4%B8%8A%E7%8F%AD%E4%B8%8D%E5%88%B0%E4%B8%A4%E5%B0%8F%E6%97%B6) — 20.3万 · 新
36. [黄景瑜隔着金晨给王楚然夹菜](https://s.weibo.com/weibo?q=%23%E9%BB%84%E6%99%AF%E7%91%9C%E9%9A%94%E7%9D%80%E9%87%91%E6%99%A8%E7%BB%99%E7%8E%8B%E6%A5%9A%E7%84%B6%E5%A4%B9%E8%8F%9C%23) — 20.3万 · 热
37. [景甜真是跟谁同框都不输](https://s.weibo.com/weibo?q=%23%E6%99%AF%E7%94%9C%E7%9C%9F%E6%98%AF%E8%B7%9F%E8%B0%81%E5%90%8C%E6%A1%86%E9%83%BD%E4%B8%8D%E8%BE%93%23) — 20.3万 · 热
38. [笔记本电脑价格涨疯了](https://s.weibo.com/weibo?q=%23%E7%AC%94%E8%AE%B0%E6%9C%AC%E7%94%B5%E8%84%91%E4%BB%B7%E6%A0%BC%E6%B6%A8%E7%96%AF%E4%BA%86%23) — 20.3万
39. [特斯拉员工工作10年的奖励](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%96%AF%E6%8B%89%E5%91%98%E5%B7%A5%E5%B7%A5%E4%BD%9C10%E5%B9%B4%E7%9A%84%E5%A5%96%E5%8A%B1%23) — 20.3万
40. [刘晓艳吐槽四六级神翻译](https://s.weibo.com/weibo?q=%E5%88%98%E6%99%93%E8%89%B3%E5%90%90%E6%A7%BD%E5%9B%9B%E5%85%AD%E7%BA%A7%E7%A5%9E%E7%BF%BB%E8%AF%91) — 20.2万 · 新
41. [钢铁侠 复活](https://s.weibo.com/weibo?q=%E9%92%A2%E9%93%81%E4%BE%A0+%E5%A4%8D%E6%B4%BB) — 20.2万 · 电影
42. [养猪博主暖阳阳被扒猪疑被吃掉](https://s.weibo.com/weibo?q=%E5%85%BB%E7%8C%AA%E5%8D%9A%E4%B8%BB%E6%9A%96%E9%98%B3%E9%98%B3%E8%A2%AB%E6%89%92%E7%8C%AA%E7%96%91%E8%A2%AB%E5%90%83%E6%8E%89) — 19.1万
43. [大帅 狂魔哥旗下主播](https://s.weibo.com/weibo?q=%E5%A4%A7%E5%B8%85+%E7%8B%82%E9%AD%94%E5%93%A5%E6%97%97%E4%B8%8B%E4%B8%BB%E6%92%AD) — 19万
44. [美国非裔男子地铁辱骂亚裔情侣被揍](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%9B%BD%E9%9D%9E%E8%A3%94%E7%94%B7%E5%AD%90%E5%9C%B0%E9%93%81%E8%BE%B1%E9%AA%82%E4%BA%9A%E8%A3%94%E6%83%85%E4%BE%A3%E8%A2%AB%E6%8F%8D%23) — 18.4万 · 新
45. [美方不支持台湾地区领导人的想法举动](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E6%96%B9%E4%B8%8D%E6%94%AF%E6%8C%81%E5%8F%B0%E6%B9%BE%E5%9C%B0%E5%8C%BA%E9%A2%86%E5%AF%BC%E4%BA%BA%E7%9A%84%E6%83%B3%E6%B3%95%E4%B8%BE%E5%8A%A8%23) — 18.3万
46. [宇树科技拟用35亿闲置资金理财](https://s.weibo.com/weibo?q=%23%E5%AE%87%E6%A0%91%E7%A7%91%E6%8A%80%E6%8B%9F%E7%94%A835%E4%BA%BF%E9%97%B2%E7%BD%AE%E8%B5%84%E9%87%91%E7%90%86%E8%B4%A2%23) — 18.2万
47. [突然理解为什么有人学东西快了](https://s.weibo.com/weibo?q=%E7%AA%81%E7%84%B6%E7%90%86%E8%A7%A3%E4%B8%BA%E4%BB%80%E4%B9%88%E6%9C%89%E4%BA%BA%E5%AD%A6%E4%B8%9C%E8%A5%BF%E5%BF%AB%E4%BA%86) — 18.2万
48. [体坛谁架枪](https://s.weibo.com/weibo?q=%E4%BD%93%E5%9D%9B%E8%B0%81%E6%9E%B6%E6%9E%AA) — 18.1万
49. [为什么精子能在女性体内活那么久](https://s.weibo.com/weibo?q=%23%E4%B8%BA%E4%BB%80%E4%B9%88%E7%B2%BE%E5%AD%90%E8%83%BD%E5%9C%A8%E5%A5%B3%E6%80%A7%E4%BD%93%E5%86%85%E6%B4%BB%E9%82%A3%E4%B9%88%E4%B9%85%23) — 17.7万
50. [孟美岐这五年的代价是什么](https://s.weibo.com/weibo?q=%23%E5%AD%9F%E7%BE%8E%E5%B2%90%E8%BF%99%E4%BA%94%E5%B9%B4%E7%9A%84%E4%BB%A3%E4%BB%B7%E6%98%AF%E4%BB%80%E4%B9%88%23) — 17.5万 · 新

### 抖音

1. [我的年度总结是吃好玩好](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%80%BB%E7%BB%93%E6%98%AF%E5%90%83%E5%A5%BD%E7%8E%A9%E5%A5%BD) — 1211.1万
2. [一条视频带你回顾2026](https://www.douyin.com/search/%E4%B8%80%E6%9D%A1%E8%A7%86%E9%A2%91%E5%B8%A6%E4%BD%A0%E5%9B%9E%E9%A1%BE2026) — 1209.4万
3. [国防部批日本推进新型军国主义](https://www.douyin.com/search/%E5%9B%BD%E9%98%B2%E9%83%A8%E6%89%B9%E6%97%A5%E6%9C%AC%E6%8E%A8%E8%BF%9B%E6%96%B0%E5%9E%8B%E5%86%9B%E5%9B%BD%E4%B8%BB%E4%B9%89) — 1209.1万
4. [G20经贸合作应因时而生与时俱进](https://www.douyin.com/search/G20%E7%BB%8F%E8%B4%B8%E5%90%88%E4%BD%9C%E5%BA%94%E5%9B%A0%E6%97%B6%E8%80%8C%E7%94%9F%E4%B8%8E%E6%97%B6%E4%BF%B1%E8%BF%9B) — 1193.9万
5. [金科股份锁定面值退市](https://www.douyin.com/search/%E9%87%91%E7%A7%91%E8%82%A1%E4%BB%BD%E9%94%81%E5%AE%9A%E9%9D%A2%E5%80%BC%E9%80%80%E5%B8%82) — 1192.4万
6. [被一口肥嘟嘟鱼火锅香晕了](https://www.douyin.com/search/%E8%A2%AB%E4%B8%80%E5%8F%A3%E8%82%A5%E5%98%9F%E5%98%9F%E9%B1%BC%E7%81%AB%E9%94%85%E9%A6%99%E6%99%95%E4%BA%86) — 1071.7万
7. [我国成功发射一箭双星](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E6%88%90%E5%8A%9F%E5%8F%91%E5%B0%84%E4%B8%80%E7%AE%AD%E5%8F%8C%E6%98%9F) — 1065万
8. [拉夫罗夫G20回应默茨纳粹言论](https://www.douyin.com/search/%E6%8B%89%E5%A4%AB%E7%BD%97%E5%A4%ABG20%E5%9B%9E%E5%BA%94%E9%BB%98%E8%8C%A8%E7%BA%B3%E7%B2%B9%E8%A8%80%E8%AE%BA) — 1063.9万
9. [人类对于奶酪的开发不足1%](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E5%AF%B9%E4%BA%8E%E5%A5%B6%E9%85%AA%E7%9A%84%E5%BC%80%E5%8F%91%E4%B8%8D%E8%B6%B31%25) — 1063.8万
10. [蓝海龟振翅告别高崎机场](https://www.douyin.com/search/%E8%93%9D%E6%B5%B7%E9%BE%9F%E6%8C%AF%E7%BF%85%E5%91%8A%E5%88%AB%E9%AB%98%E5%B4%8E%E6%9C%BA%E5%9C%BA) — 992万
11. [湖北宜昌多条高速因大雪管制](https://www.douyin.com/search/%E6%B9%96%E5%8C%97%E5%AE%9C%E6%98%8C%E5%A4%9A%E6%9D%A1%E9%AB%98%E9%80%9F%E5%9B%A0%E5%A4%A7%E9%9B%AA%E7%AE%A1%E5%88%B6) — 943.7万
12. [上抖音挑战苏翊鸣](https://www.douyin.com/search/%E4%B8%8A%E6%8A%96%E9%9F%B3%E6%8C%91%E6%88%98%E8%8B%8F%E7%BF%8A%E9%B8%A3) — 943.6万
13. [我国多领域重大工程传来好消息](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E5%A4%9A%E9%A2%86%E5%9F%9F%E9%87%8D%E5%A4%A7%E5%B7%A5%E7%A8%8B%E4%BC%A0%E6%9D%A5%E5%A5%BD%E6%B6%88%E6%81%AF) — 943.5万
14. [甘肃会宁5.8级地震为何伤亡较重](https://www.douyin.com/search/%E7%94%98%E8%82%83%E4%BC%9A%E5%AE%815.8%E7%BA%A7%E5%9C%B0%E9%9C%87%E4%B8%BA%E4%BD%95%E4%BC%A4%E4%BA%A1%E8%BE%83%E9%87%8D) — 937.2万
15. [11月辟谣榜](https://www.douyin.com/search/11%E6%9C%88%E8%BE%9F%E8%B0%A3%E6%A6%9C) — 935.3万
16. [复仇者联盟5预售票房近3亿](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E9%A2%84%E5%94%AE%E7%A5%A8%E6%88%BF%E8%BF%913%E4%BA%BF) — 933.8万
17. [国防部：美国民众不会为台湾而战](https://www.douyin.com/search/%E5%9B%BD%E9%98%B2%E9%83%A8%EF%BC%9A%E7%BE%8E%E5%9B%BD%E6%B0%91%E4%BC%97%E4%B8%8D%E4%BC%9A%E4%B8%BA%E5%8F%B0%E6%B9%BE%E8%80%8C%E6%88%98) — 927.5万
18. [泰国将向外国游客收取旅游入境费](https://www.douyin.com/search/%E6%B3%B0%E5%9B%BD%E5%B0%86%E5%90%91%E5%A4%96%E5%9B%BD%E6%B8%B8%E5%AE%A2%E6%94%B6%E5%8F%96%E6%97%85%E6%B8%B8%E5%85%A5%E5%A2%83%E8%B4%B9) — 926.1万
19. [交换武汉雪景神图](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E6%AD%A6%E6%B1%89%E9%9B%AA%E6%99%AF%E7%A5%9E%E5%9B%BE) — 922.9万
20. [和平精英刺激杯突围赛第一日](https://www.douyin.com/search/%E5%92%8C%E5%B9%B3%E7%B2%BE%E8%8B%B1%E5%88%BA%E6%BF%80%E6%9D%AF%E7%AA%81%E5%9B%B4%E8%B5%9B%E7%AC%AC%E4%B8%80%E6%97%A5) — 916.7万
21. [旅韩大熊猫睿宝辉宝平安抵达成都](https://www.douyin.com/search/%E6%97%85%E9%9F%A9%E5%A4%A7%E7%86%8A%E7%8C%AB%E7%9D%BF%E5%AE%9D%E8%BE%89%E5%AE%9D%E5%B9%B3%E5%AE%89%E6%8A%B5%E8%BE%BE%E6%88%90%E9%83%BD) — 914.9万
22. [此刻的生活大结局](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E5%A4%A7%E7%BB%93%E5%B1%80) — 914.3万
23. [甘肃会宁地震已致62人遇难](https://www.douyin.com/search/%E7%94%98%E8%82%83%E4%BC%9A%E5%AE%81%E5%9C%B0%E9%9C%87%E5%B7%B2%E8%87%B462%E4%BA%BA%E9%81%87%E9%9A%BE) — 913.8万
24. [剑出鞘恩怨了谁笑](https://www.douyin.com/search/%E5%89%91%E5%87%BA%E9%9E%98%E6%81%A9%E6%80%A8%E4%BA%86%E8%B0%81%E7%AC%91) — 913.5万
25. [所有人进入大雨时代文王篇](https://www.douyin.com/search/%E6%89%80%E6%9C%89%E4%BA%BA%E8%BF%9B%E5%85%A5%E5%A4%A7%E9%9B%A8%E6%97%B6%E4%BB%A3%E6%96%87%E7%8E%8B%E7%AF%87) — 912.1万
26. [一件暖fufu外套承包整个冬天](https://www.douyin.com/search/%E4%B8%80%E4%BB%B6%E6%9A%96fufu%E5%A4%96%E5%A5%97%E6%89%BF%E5%8C%85%E6%95%B4%E4%B8%AA%E5%86%AC%E5%A4%A9) — 910.2万
27. [特朗普海湖庄园设G20晚宴](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E6%B5%B7%E6%B9%96%E5%BA%84%E5%9B%AD%E8%AE%BEG20%E6%99%9A%E5%AE%B4) — 909.8万
28. [新年将至手势舞](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E5%B0%86%E8%87%B3%E6%89%8B%E5%8A%BF%E8%88%9E) — 907.2万
29. [普京以视频形式出席G20峰会](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E4%BB%A5%E8%A7%86%E9%A2%91%E5%BD%A2%E5%BC%8F%E5%87%BA%E5%B8%ADG20%E5%B3%B0%E4%BC%9A) — 904万
30. [武汉暴雪](https://www.douyin.com/search/%E6%AD%A6%E6%B1%89%E6%9A%B4%E9%9B%AA) — 893.4万
31. [赵心童晋级苏格兰公开赛32强](https://www.douyin.com/search/%E8%B5%B5%E5%BF%83%E7%AB%A5%E6%99%8B%E7%BA%A7%E8%8B%8F%E6%A0%BC%E5%85%B0%E5%85%AC%E5%BC%80%E8%B5%9B32%E5%BC%BA) — 854.2万
32. [旅韩大熊猫睿宝辉宝平安回国](https://www.douyin.com/search/%E6%97%85%E9%9F%A9%E5%A4%A7%E7%86%8A%E7%8C%AB%E7%9D%BF%E5%AE%9D%E8%BE%89%E5%AE%9D%E5%B9%B3%E5%AE%89%E5%9B%9E%E5%9B%BD) — 845万
33. [马刺客场117:113险胜骑士](https://www.douyin.com/search/%E9%A9%AC%E5%88%BA%E5%AE%A2%E5%9C%BA117:113%E9%99%A9%E8%83%9C%E9%AA%91%E5%A3%AB) — 839.7万
34. [76人不敌魔术惨遭四连败](https://www.douyin.com/search/76%E4%BA%BA%E4%B8%8D%E6%95%8C%E9%AD%94%E6%9C%AF%E6%83%A8%E9%81%AD%E5%9B%9B%E8%BF%9E%E8%B4%A5) — 832.6万
35. [又给您添麻烦了](https://www.douyin.com/search/%E5%8F%88%E7%BB%99%E6%82%A8%E6%B7%BB%E9%BA%BB%E7%83%A6%E4%BA%86) — 832.2万
36. [明年经济三类人群迎利好](https://www.douyin.com/search/%E6%98%8E%E5%B9%B4%E7%BB%8F%E6%B5%8E%E4%B8%89%E7%B1%BB%E4%BA%BA%E7%BE%A4%E8%BF%8E%E5%88%A9%E5%A5%BD) — 828万
37. [哈尔滨冰雪大世界正式开园](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E5%86%B0%E9%9B%AA%E5%A4%A7%E4%B8%96%E7%95%8C%E6%AD%A3%E5%BC%8F%E5%BC%80%E5%9B%AD) — 814.9万
38. [云初令谢家人全是爱你老己](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E8%B0%A2%E5%AE%B6%E4%BA%BA%E5%85%A8%E6%98%AF%E7%88%B1%E4%BD%A0%E8%80%81%E5%B7%B1) — 809.5万
39. [刺激杯青稚零封晋级](https://www.douyin.com/search/%E5%88%BA%E6%BF%80%E6%9D%AF%E9%9D%92%E7%A8%9A%E9%9B%B6%E5%B0%81%E6%99%8B%E7%BA%A7) — 800.1万
40. [满脑子都是依然请你抱着我](https://www.douyin.com/search/%E6%BB%A1%E8%84%91%E5%AD%90%E9%83%BD%E6%98%AF%E4%BE%9D%E7%84%B6%E8%AF%B7%E4%BD%A0%E6%8A%B1%E7%9D%80%E6%88%91) — 799万
41. [天准科技创始人徐一华病逝](https://www.douyin.com/search/%E5%A4%A9%E5%87%86%E7%A7%91%E6%8A%80%E5%88%9B%E5%A7%8B%E4%BA%BA%E5%BE%90%E4%B8%80%E5%8D%8E%E7%97%85%E9%80%9D) — 789.6万
42. [在你眼中我是谁](https://www.douyin.com/search/%E5%9C%A8%E4%BD%A0%E7%9C%BC%E4%B8%AD%E6%88%91%E6%98%AF%E8%B0%81) — 786.8万
43. [江辰杀死了这个冬天](https://www.douyin.com/search/%E6%B1%9F%E8%BE%B0%E6%9D%80%E6%AD%BB%E4%BA%86%E8%BF%99%E4%B8%AA%E5%86%AC%E5%A4%A9) — 785.7万
44. [玉麒麟接手LVG战队](https://www.douyin.com/search/%E7%8E%89%E9%BA%92%E9%BA%9F%E6%8E%A5%E6%89%8BLVG%E6%88%98%E9%98%9F) — 785万
45. [我在热梗班等你](https://www.douyin.com/search/%E6%88%91%E5%9C%A8%E7%83%AD%E6%A2%97%E7%8F%AD%E7%AD%89%E4%BD%A0) — 784.6万
46. [萌宝谈多情必多疑](https://www.douyin.com/search/%E8%90%8C%E5%AE%9D%E8%B0%88%E5%A4%9A%E6%83%85%E5%BF%85%E5%A4%9A%E7%96%91) — 784.5万
47. [这个冬天和爱的人一起打雪仗](https://www.douyin.com/search/%E8%BF%99%E4%B8%AA%E5%86%AC%E5%A4%A9%E5%92%8C%E7%88%B1%E7%9A%84%E4%BA%BA%E4%B8%80%E8%B5%B7%E6%89%93%E9%9B%AA%E4%BB%97) — 784.2万
48. [浙BA安吉110:99宁海](https://www.douyin.com/search/%E6%B5%99BA%E5%AE%89%E5%90%89110:99%E5%AE%81%E6%B5%B7) — 783.9万
49. [一口气看完复联5首场太爽了](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E7%9C%8B%E5%AE%8C%E5%A4%8D%E8%81%945%E9%A6%96%E5%9C%BA%E5%A4%AA%E7%88%BD%E4%BA%86) — 783.2万
50. [严成玹想成为你专属的欧巴](https://www.douyin.com/search/%E4%B8%A5%E6%88%90%E7%8E%B9%E6%83%B3%E6%88%90%E4%B8%BA%E4%BD%A0%E4%B8%93%E5%B1%9E%E7%9A%84%E6%AC%A7%E5%B7%B4) — 782.3万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-16.md)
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
