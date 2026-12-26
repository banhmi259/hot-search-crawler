# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-26 17:06**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [后会友期节目组太傲慢了](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E8%8A%82%E7%9B%AE%E7%BB%84%E5%A4%AA%E5%82%B2%E6%85%A2%E4%BA%86%23) — 114.8万 · 新
2. [10元咖啡10元肠粉100块没了](https://s.weibo.com/weibo?q=10%E5%85%83%E5%92%96%E5%95%A110%E5%85%83%E8%82%A0%E7%B2%89100%E5%9D%97%E6%B2%A1%E4%BA%86) — 113.1万 · 新
3. [在编教师直播间大肆宣扬教师身份](https://s.weibo.com/weibo?q=%23%E5%9C%A8%E7%BC%96%E6%95%99%E5%B8%88%E7%9B%B4%E6%92%AD%E9%97%B4%E5%A4%A7%E8%82%86%E5%AE%A3%E6%89%AC%E6%95%99%E5%B8%88%E8%BA%AB%E4%BB%BD%23) — 85.5万 · 新
4. [PEL春季赛公示期](https://s.weibo.com/weibo?q=%23PEL%E6%98%A5%E5%AD%A3%E8%B5%9B%E5%85%AC%E7%A4%BA%E6%9C%9F%23) — 81.9万
5. [2026这些突破振奋人心](https://s.weibo.com/weibo?q=%232026%E8%BF%99%E4%BA%9B%E7%AA%81%E7%A0%B4%E6%8C%AF%E5%A5%8B%E4%BA%BA%E5%BF%83%23) — 68万 · 新
6. [财政加码投资于人厚植民生福祉](https://s.weibo.com/weibo?q=%23%E8%B4%A2%E6%94%BF%E5%8A%A0%E7%A0%81%E6%8A%95%E8%B5%84%E4%BA%8E%E4%BA%BA%E5%8E%9A%E6%A4%8D%E6%B0%91%E7%94%9F%E7%A6%8F%E7%A5%89%23) — 67.4万
7. [詹姆斯vs詹姆斯](https://s.weibo.com/weibo?q=%E8%A9%B9%E5%A7%86%E6%96%AFvs%E8%A9%B9%E5%A7%86%E6%96%AF) — 64.3万 · 新
8. [豆包反复提醒男子就医查出颅内出血](https://s.weibo.com/weibo?q=%23%E8%B1%86%E5%8C%85%E5%8F%8D%E5%A4%8D%E6%8F%90%E9%86%92%E7%94%B7%E5%AD%90%E5%B0%B1%E5%8C%BB%E6%9F%A5%E5%87%BA%E9%A2%85%E5%86%85%E5%87%BA%E8%A1%80%23) — 58.7万 · 热
9. [麦当劳回应河南餐厅暂停营业](https://s.weibo.com/weibo?q=%23%E9%BA%A6%E5%BD%93%E5%8A%B3%E5%9B%9E%E5%BA%94%E6%B2%B3%E5%8D%97%E9%A4%90%E5%8E%85%E6%9A%82%E5%81%9C%E8%90%A5%E4%B8%9A%23) — 50.7万 · 新
10. [中国AI公司拒绝向Anthropic授权](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BDAI%E5%85%AC%E5%8F%B8%E6%8B%92%E7%BB%9D%E5%90%91Anthropic%E6%8E%88%E6%9D%83%23) — 48.8万
11. [厉娜还在跨晚许飞已经在春晚了](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C%E8%BF%98%E5%9C%A8%E8%B7%A8%E6%99%9A%E8%AE%B8%E9%A3%9E%E5%B7%B2%E7%BB%8F%E5%9C%A8%E6%98%A5%E6%99%9A%E4%BA%86) — 42.4万
12. [瑶霜冬藏皮肤首曝](https://s.weibo.com/weibo?q=%E7%91%B6%E9%9C%9C%E5%86%AC%E8%97%8F%E7%9A%AE%E8%82%A4%E9%A6%96%E6%9B%9D) — 41.9万 · 新
13. [英国首相称希望学习中国](https://s.weibo.com/weibo?q=%23%E8%8B%B1%E5%9B%BD%E9%A6%96%E7%9B%B8%E7%A7%B0%E5%B8%8C%E6%9C%9B%E5%AD%A6%E4%B9%A0%E4%B8%AD%E5%9B%BD%23) — 41万
14. [金晨曾回应庆余年2叶灵儿换角事件](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%99%A8%E6%9B%BE%E5%9B%9E%E5%BA%94%E5%BA%86%E4%BD%99%E5%B9%B42%E5%8F%B6%E7%81%B5%E5%84%BF%E6%8D%A2%E8%A7%92%E4%BA%8B%E4%BB%B6%23) — 38.5万 · 热
15. [厉娜 想和好](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C+%E6%83%B3%E5%92%8C%E5%A5%BD) — 38.2万 · 综艺
16. [詹姆斯布朗尼首次父子对决](https://s.weibo.com/weibo?q=%23%E8%A9%B9%E5%A7%86%E6%96%AF%E5%B8%83%E6%9C%97%E5%B0%BC%E9%A6%96%E6%AC%A1%E7%88%B6%E5%AD%90%E5%AF%B9%E5%86%B3%23) — 33.8万
17. [89岁院士直言不喜欢中国最帅院士称号](https://s.weibo.com/weibo?q=%2389%E5%B2%81%E9%99%A2%E5%A3%AB%E7%9B%B4%E8%A8%80%E4%B8%8D%E5%96%9C%E6%AC%A2%E4%B8%AD%E5%9B%BD%E6%9C%80%E5%B8%85%E9%99%A2%E5%A3%AB%E7%A7%B0%E5%8F%B7%23) — 32.6万
18. [后会友期 芒果赚翻了](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F+%E8%8A%92%E6%9E%9C%E8%B5%9A%E7%BF%BB%E4%BA%86) — 32.4万 · 热
19. [王者心魔六耳业火焚心皮肤](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E8%80%85%E5%BF%83%E9%AD%94%E5%85%AD%E8%80%B3%E4%B8%9A%E7%81%AB%E7%84%9A%E5%BF%83%E7%9A%AE%E8%82%A4%23) — 32.1万 · 新
20. [人类简史作者预言AI两种结局](https://s.weibo.com/weibo?q=%E4%BA%BA%E7%B1%BB%E7%AE%80%E5%8F%B2%E4%BD%9C%E8%80%85%E9%A2%84%E8%A8%80AI%E4%B8%A4%E7%A7%8D%E7%BB%93%E5%B1%80) — 31.8万
21. [保洁大叔直播包饺子赞助超一年工资](https://s.weibo.com/weibo?q=%E4%BF%9D%E6%B4%81%E5%A4%A7%E5%8F%94%E7%9B%B4%E6%92%AD%E5%8C%85%E9%A5%BA%E5%AD%90%E8%B5%9E%E5%8A%A9%E8%B6%85%E4%B8%80%E5%B9%B4%E5%B7%A5%E8%B5%84) — 29.7万
22. [人民日报评上海打车新规](https://s.weibo.com/weibo?q=%23%E4%BA%BA%E6%B0%91%E6%97%A5%E6%8A%A5%E8%AF%84%E4%B8%8A%E6%B5%B7%E6%89%93%E8%BD%A6%E6%96%B0%E8%A7%84%23) — 29.6万
23. [第一批严重依赖AI者已经出现了](https://s.weibo.com/weibo?q=%E7%AC%AC%E4%B8%80%E6%89%B9%E4%B8%A5%E9%87%8D%E4%BE%9D%E8%B5%96AI%E8%80%85%E5%B7%B2%E7%BB%8F%E5%87%BA%E7%8E%B0%E4%BA%86) — 29.6万
24. [广东人在零下36度漠河扎帐篷露营](https://s.weibo.com/weibo?q=%23%E5%B9%BF%E4%B8%9C%E4%BA%BA%E5%9C%A8%E9%9B%B6%E4%B8%8B36%E5%BA%A6%E6%BC%A0%E6%B2%B3%E6%89%8E%E5%B8%90%E7%AF%B7%E9%9C%B2%E8%90%A5%23) — 29.5万
25. [韩国人为何爱生娃了](https://s.weibo.com/weibo?q=%23%E9%9F%A9%E5%9B%BD%E4%BA%BA%E4%B8%BA%E4%BD%95%E7%88%B1%E7%94%9F%E5%A8%83%E4%BA%86%23) — 29.5万
26. [警方通报许某某高坠死亡](https://s.weibo.com/weibo?q=%23%E8%AD%A6%E6%96%B9%E9%80%9A%E6%8A%A5%E8%AE%B8%E6%9F%90%E6%9F%90%E9%AB%98%E5%9D%A0%E6%AD%BB%E4%BA%A1%23) — 29.4万 · 热
27. [月薪5000未来年收入100万](https://s.weibo.com/weibo?q=%E6%9C%88%E8%96%AA5000%E6%9C%AA%E6%9D%A5%E5%B9%B4%E6%94%B6%E5%85%A5100%E4%B8%87) — 29.4万 · 热
28. [认不出张佳宁了](https://s.weibo.com/weibo?q=%E8%AE%A4%E4%B8%8D%E5%87%BA%E5%BC%A0%E4%BD%B3%E5%AE%81%E4%BA%86) — 29.3万 · 热
29. [王楚然直播氛围和金晨完全不一样](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E7%9B%B4%E6%92%AD%E6%B0%9B%E5%9B%B4%E5%92%8C%E9%87%91%E6%99%A8%E5%AE%8C%E5%85%A8%E4%B8%8D%E4%B8%80%E6%A0%B7%23) — 29.3万 · 新
30. [黄多多 小孩装大人](https://s.weibo.com/weibo?q=%E9%BB%84%E5%A4%9A%E5%A4%9A+%E5%B0%8F%E5%AD%A9%E8%A3%85%E5%A4%A7%E4%BA%BA) — 29.2万 · 热
31. [白小纯发文](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%8F%91%E6%96%87%23) — 29.2万
32. [医生一百多斤踩孩子做康复](https://s.weibo.com/weibo?q=%E5%8C%BB%E7%94%9F%E4%B8%80%E7%99%BE%E5%A4%9A%E6%96%A4%E8%B8%A9%E5%AD%A9%E5%AD%90%E5%81%9A%E5%BA%B7%E5%A4%8D) — 27.7万 · 新
33. [美国一AI公司囤了850吨实体书](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%9B%BD%E4%B8%80AI%E5%85%AC%E5%8F%B8%E5%9B%A4%E4%BA%86850%E5%90%A8%E5%AE%9E%E4%BD%93%E4%B9%A6%23) — 26.8万
34. [许飞给厉娜写信 赛级文青的文采](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E%E7%BB%99%E5%8E%89%E5%A8%9C%E5%86%99%E4%BF%A1+%E8%B5%9B%E7%BA%A7%E6%96%87%E9%9D%92%E7%9A%84%E6%96%87%E9%87%87) — 26.4万 · 新
35. [车船税明年有重要调整](https://s.weibo.com/weibo?q=%23%E8%BD%A6%E8%88%B9%E7%A8%8E%E6%98%8E%E5%B9%B4%E6%9C%89%E9%87%8D%E8%A6%81%E8%B0%83%E6%95%B4%23) — 25.6万
36. [我们生活在南京](https://s.weibo.com/weibo?q=%E6%88%91%E4%BB%AC%E7%94%9F%E6%B4%BB%E5%9C%A8%E5%8D%97%E4%BA%AC) — 25.5万 · 新
37. [乒超空座率近九成](https://s.weibo.com/weibo?q=%23%E4%B9%92%E8%B6%85%E7%A9%BA%E5%BA%A7%E7%8E%87%E8%BF%91%E4%B9%9D%E6%88%90%23) — 25.5万 · 新
38. [只有辛芷蕾没有李宇春的微信](https://s.weibo.com/weibo?q=%23%E5%8F%AA%E6%9C%89%E8%BE%9B%E8%8A%B7%E8%95%BE%E6%B2%A1%E6%9C%89%E6%9D%8E%E5%AE%87%E6%98%A5%E7%9A%84%E5%BE%AE%E4%BF%A1%23) — 25.5万 · 综艺
39. [李雪琴跟刘浩存一样瘦](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E9%9B%AA%E7%90%B4%E8%B7%9F%E5%88%98%E6%B5%A9%E5%AD%98%E4%B8%80%E6%A0%B7%E7%98%A6%23) — 25.4万 · 剧集
40. [一个综艺咋闹成这样了](https://s.weibo.com/weibo?q=%23%E4%B8%80%E4%B8%AA%E7%BB%BC%E8%89%BA%E5%92%8B%E9%97%B9%E6%88%90%E8%BF%99%E6%A0%B7%E4%BA%86%23) — 25.3万 · 热
41. [黄多多在妈妈的镜头下更漂亮了](https://s.weibo.com/weibo?q=%23%E9%BB%84%E5%A4%9A%E5%A4%9A%E5%9C%A8%E5%A6%88%E5%A6%88%E7%9A%84%E9%95%9C%E5%A4%B4%E4%B8%8B%E6%9B%B4%E6%BC%82%E4%BA%AE%E4%BA%86%23) — 25.3万 · 热
42. [李勒优的拼豆店比晋妈的面馆生意好](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E5%8B%92%E4%BC%98%E7%9A%84%E6%8B%BC%E8%B1%86%E5%BA%97%E6%AF%94%E6%99%8B%E5%A6%88%E7%9A%84%E9%9D%A2%E9%A6%86%E7%94%9F%E6%84%8F%E5%A5%BD%23) — 25.1万 · 热
43. [误扔女友陪了20年的兔子](https://s.weibo.com/weibo?q=%E8%AF%AF%E6%89%94%E5%A5%B3%E5%8F%8B%E9%99%AA%E4%BA%8620%E5%B9%B4%E7%9A%84%E5%85%94%E5%AD%90) — 25万
44. [我是家乡代言人](https://s.weibo.com/weibo?q=%23%E6%88%91%E6%98%AF%E5%AE%B6%E4%B9%A1%E4%BB%A3%E8%A8%80%E4%BA%BA%23) — 24.9万
45. [林更新虞书欣澄清恋情传闻](https://s.weibo.com/weibo?q=%23%E6%9E%97%E6%9B%B4%E6%96%B0%E8%99%9E%E4%B9%A6%E6%AC%A3%E6%BE%84%E6%B8%85%E6%81%8B%E6%83%85%E4%BC%A0%E9%97%BB%23) — 24.9万 · 新
46. [紫色大丽花](https://s.weibo.com/weibo?q=%E7%B4%AB%E8%89%B2%E5%A4%A7%E4%B8%BD%E8%8A%B1) — 24.9万 · 剧集
47. [海底捞 金晨](https://s.weibo.com/weibo?q=%E6%B5%B7%E5%BA%95%E6%8D%9E+%E9%87%91%E6%99%A8) — 24.7万 · 热
48. [拆迁款487万不买房住酒店](https://s.weibo.com/weibo?q=%E6%8B%86%E8%BF%81%E6%AC%BE487%E4%B8%87%E4%B8%8D%E4%B9%B0%E6%88%BF%E4%BD%8F%E9%85%92%E5%BA%97) — 24.5万 · 新
49. [海底捞午餐肉卖得更好了](https://s.weibo.com/weibo?q=%E6%B5%B7%E5%BA%95%E6%8D%9E%E5%8D%88%E9%A4%90%E8%82%89%E5%8D%96%E5%BE%97%E6%9B%B4%E5%A5%BD%E4%BA%86) — 24.3万 · 热
50. [东风日产NX7上市首月大定超1.8万](https://s.weibo.com/weibo?q=%23%E4%B8%9C%E9%A3%8E%E6%97%A5%E4%BA%A7NX7%E4%B8%8A%E5%B8%82%E9%A6%96%E6%9C%88%E5%A4%A7%E5%AE%9A%E8%B6%851.8%E4%B8%87%23) — 24万 · 新

### 抖音

1. [俄乌互指对方违反停火规定](https://www.douyin.com/search/%E4%BF%84%E4%B9%8C%E4%BA%92%E6%8C%87%E5%AF%B9%E6%96%B9%E8%BF%9D%E5%8F%8D%E5%81%9C%E7%81%AB%E8%A7%84%E5%AE%9A) — 1211.7万
2. [用一篇长文回顾我的2026](https://www.douyin.com/search/%E7%94%A8%E4%B8%80%E7%AF%87%E9%95%BF%E6%96%87%E5%9B%9E%E9%A1%BE%E6%88%91%E7%9A%842026) — 1192.8万
3. [NBA首次上演詹姆斯父子对决](https://www.douyin.com/search/NBA%E9%A6%96%E6%AC%A1%E4%B8%8A%E6%BC%94%E8%A9%B9%E5%A7%86%E6%96%AF%E7%88%B6%E5%AD%90%E5%AF%B9%E5%86%B3) — 1188.1万
4. [76人大胜湖人](https://www.douyin.com/search/76%E4%BA%BA%E5%A4%A7%E8%83%9C%E6%B9%96%E4%BA%BA) — 1176.3万
5. [央行：完善资本市场稳市机制](https://www.douyin.com/search/%E5%A4%AE%E8%A1%8C%EF%BC%9A%E5%AE%8C%E5%96%84%E8%B5%84%E6%9C%AC%E5%B8%82%E5%9C%BA%E7%A8%B3%E5%B8%82%E6%9C%BA%E5%88%B6) — 1167.1万
6. [你失约的威海我替你去了](https://www.douyin.com/search/%E4%BD%A0%E5%A4%B1%E7%BA%A6%E7%9A%84%E5%A8%81%E6%B5%B7%E6%88%91%E6%9B%BF%E4%BD%A0%E5%8E%BB%E4%BA%86) — 1162.2万
7. [惠民生增后劲](https://www.douyin.com/search/%E6%83%A0%E6%B0%91%E7%94%9F%E5%A2%9E%E5%90%8E%E5%8A%B2) — 1148.7万
8. [北京地铁22号线通车运营](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E5%9C%B0%E9%93%8122%E5%8F%B7%E7%BA%BF%E9%80%9A%E8%BD%A6%E8%BF%90%E8%90%A5) — 1142.3万
9. [TES官宣369离队](https://www.douyin.com/search/TES%E5%AE%98%E5%AE%A3369%E7%A6%BB%E9%98%9F) — 1126.6万
10. [尼克斯4年2.2亿续约唐斯](https://www.douyin.com/search/%E5%B0%BC%E5%85%8B%E6%96%AF4%E5%B9%B42.2%E4%BA%BF%E7%BB%AD%E7%BA%A6%E5%94%90%E6%96%AF) — 1120.8万
11. [热雪新疆e起来](https://www.douyin.com/search/%E7%83%AD%E9%9B%AA%E6%96%B0%E7%96%86e%E8%B5%B7%E6%9D%A5) — 1117.5万
12. [王者荣耀S46新赛季优化汇总](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80S46%E6%96%B0%E8%B5%9B%E5%AD%A3%E4%BC%98%E5%8C%96%E6%B1%87%E6%80%BB) — 1110.2万
13. [查看你的抖音2026年度回忆](https://www.douyin.com/search/%E6%9F%A5%E7%9C%8B%E4%BD%A0%E7%9A%84%E6%8A%96%E9%9F%B32026%E5%B9%B4%E5%BA%A6%E5%9B%9E%E5%BF%86) — 1109.2万
14. [推动消费扩容提质](https://www.douyin.com/search/%E6%8E%A8%E5%8A%A8%E6%B6%88%E8%B4%B9%E6%89%A9%E5%AE%B9%E6%8F%90%E8%B4%A8) — 1107.7万
15. [Coke杯四强出炉复活投票开启](https://www.douyin.com/search/Coke%E6%9D%AF%E5%9B%9B%E5%BC%BA%E5%87%BA%E7%82%89%E5%A4%8D%E6%B4%BB%E6%8A%95%E7%A5%A8%E5%BC%80%E5%90%AF) — 1105.9万
16. [掘金116:108战胜勇士](https://www.douyin.com/search/%E6%8E%98%E9%87%91116:108%E6%88%98%E8%83%9C%E5%8B%87%E5%A3%AB) — 1055.9万
17. [特朗普将签署芯片管制法案](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E5%B0%86%E7%AD%BE%E7%BD%B2%E8%8A%AF%E7%89%87%E7%AE%A1%E5%88%B6%E6%B3%95%E6%A1%88) — 1052.7万
18. [新年我给搭子加个冕](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E6%88%91%E7%BB%99%E6%90%AD%E5%AD%90%E5%8A%A0%E4%B8%AA%E5%86%95) — 1047.7万
19. [普京签署总统令征兵28.6万人](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E7%AD%BE%E7%BD%B2%E6%80%BB%E7%BB%9F%E4%BB%A4%E5%BE%81%E5%85%B528.6%E4%B8%87%E4%BA%BA) — 940.5万
20. [蒙古国11省遭遇白灾极端天气](https://www.douyin.com/search/%E8%92%99%E5%8F%A4%E5%9B%BD11%E7%9C%81%E9%81%AD%E9%81%87%E7%99%BD%E7%81%BE%E6%9E%81%E7%AB%AF%E5%A4%A9%E6%B0%94) — 933.9万
21. [2027年公历与2021年完全重合](https://www.douyin.com/search/2027%E5%B9%B4%E5%85%AC%E5%8E%86%E4%B8%8E2021%E5%B9%B4%E5%AE%8C%E5%85%A8%E9%87%8D%E5%90%88) — 933.1万
22. [外交部回应美芯片出口管制法案](https://www.douyin.com/search/%E5%A4%96%E4%BA%A4%E9%83%A8%E5%9B%9E%E5%BA%94%E7%BE%8E%E8%8A%AF%E7%89%87%E5%87%BA%E5%8F%A3%E7%AE%A1%E5%88%B6%E6%B3%95%E6%A1%88) — 932万
23. [村驴白菜酥锅交作业了](https://www.douyin.com/search/%E6%9D%91%E9%A9%B4%E7%99%BD%E8%8F%9C%E9%85%A5%E9%94%85%E4%BA%A4%E4%BD%9C%E4%B8%9A%E4%BA%86) — 928.5万
24. [冬天咕嘟一口热乎的](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E5%92%95%E5%98%9F%E4%B8%80%E5%8F%A3%E7%83%AD%E4%B9%8E%E7%9A%84) — 927.6万
25. [你的跨年NPC人脉来了](https://www.douyin.com/search/%E4%BD%A0%E7%9A%84%E8%B7%A8%E5%B9%B4NPC%E4%BA%BA%E8%84%89%E6%9D%A5%E4%BA%86) — 926.7万
26. [你不必衣锦也可以还乡](https://www.douyin.com/search/%E4%BD%A0%E4%B8%8D%E5%BF%85%E8%A1%A3%E9%94%A6%E4%B9%9F%E5%8F%AF%E4%BB%A5%E8%BF%98%E4%B9%A1) — 925.5万
27. [庆祝2026的每一个时刻](https://www.douyin.com/search/%E5%BA%86%E7%A5%9D2026%E7%9A%84%E6%AF%8F%E4%B8%80%E4%B8%AA%E6%97%B6%E5%88%BB) — 923.2万
28. [古巴国家主席：必须加强战备](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E5%9B%BD%E5%AE%B6%E4%B8%BB%E5%B8%AD%EF%BC%9A%E5%BF%85%E9%A1%BB%E5%8A%A0%E5%BC%BA%E6%88%98%E5%A4%87) — 921.5万
29. [四川泸州市泸县发生3.9级地震](https://www.douyin.com/search/%E5%9B%9B%E5%B7%9D%E6%B3%B8%E5%B7%9E%E5%B8%82%E6%B3%B8%E5%8E%BF%E5%8F%91%E7%94%9F3.9%E7%BA%A7%E5%9C%B0%E9%9C%87) — 919.9万
30. [Anthropic的“焚书运动”](https://www.douyin.com/search/Anthropic%E7%9A%84%E2%80%9C%E7%84%9A%E4%B9%A6%E8%BF%90%E5%8A%A8%E2%80%9D) — 916.6万
31. [下载APP可领高额养老金系谣言](https://www.douyin.com/search/%E4%B8%8B%E8%BD%BDAPP%E5%8F%AF%E9%A2%86%E9%AB%98%E9%A2%9D%E5%85%BB%E8%80%81%E9%87%91%E7%B3%BB%E8%B0%A3%E8%A8%80) — 916.3万
32. [请原地结婚官宣定档](https://www.douyin.com/search/%E8%AF%B7%E5%8E%9F%E5%9C%B0%E7%BB%93%E5%A9%9A%E5%AE%98%E5%AE%A3%E5%AE%9A%E6%A1%A3) — 913.2万
33. [这日子没法过了](https://www.douyin.com/search/%E8%BF%99%E6%97%A5%E5%AD%90%E6%B2%A1%E6%B3%95%E8%BF%87%E4%BA%86) — 912.7万
34. [秋冬女生的年度风格穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%A5%B3%E7%94%9F%E7%9A%84%E5%B9%B4%E5%BA%A6%E9%A3%8E%E6%A0%BC%E7%A9%BF%E6%90%AD) — 907.8万
35. [紫色大丽花小分队花式安利](https://www.douyin.com/search/%E7%B4%AB%E8%89%B2%E5%A4%A7%E4%B8%BD%E8%8A%B1%E5%B0%8F%E5%88%86%E9%98%9F%E8%8A%B1%E5%BC%8F%E5%AE%89%E5%88%A9) — 902.2万
36. [吴克群陪刘德文护送老兵回家](https://www.douyin.com/search/%E5%90%B4%E5%85%8B%E7%BE%A4%E9%99%AA%E5%88%98%E5%BE%B7%E6%96%87%E6%8A%A4%E9%80%81%E8%80%81%E5%85%B5%E5%9B%9E%E5%AE%B6) — 892.2万
37. [北京地铁22号线发车](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E5%9C%B0%E9%93%8122%E5%8F%B7%E7%BA%BF%E5%8F%91%E8%BD%A6) — 877.4万
38. [开元名都酒店强制客人下载App](https://www.douyin.com/search/%E5%BC%80%E5%85%83%E5%90%8D%E9%83%BD%E9%85%92%E5%BA%97%E5%BC%BA%E5%88%B6%E5%AE%A2%E4%BA%BA%E4%B8%8B%E8%BD%BDApp) — 874.1万
39. [年度零食红黑榜测评](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E9%9B%B6%E9%A3%9F%E7%BA%A2%E9%BB%91%E6%A6%9C%E6%B5%8B%E8%AF%84) — 861.6万
40. [哈尔滨的审美已next level](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E7%9A%84%E5%AE%A1%E7%BE%8E%E5%B7%B2next%20level) — 844.7万
41. [你到底在为谁等待](https://www.douyin.com/search/%E4%BD%A0%E5%88%B0%E5%BA%95%E5%9C%A8%E4%B8%BA%E8%B0%81%E7%AD%89%E5%BE%85) — 828万
42. [许飞厉娜没和好](https://www.douyin.com/search/%E8%AE%B8%E9%A3%9E%E5%8E%89%E5%A8%9C%E6%B2%A1%E5%92%8C%E5%A5%BD) — 826.2万
43. [鸣潮二创已经卷到做电影了](https://www.douyin.com/search/%E9%B8%A3%E6%BD%AE%E4%BA%8C%E5%88%9B%E5%B7%B2%E7%BB%8F%E5%8D%B7%E5%88%B0%E5%81%9A%E7%94%B5%E5%BD%B1%E4%BA%86) — 825万
44. [大主宰年番3开播](https://www.douyin.com/search/%E5%A4%A7%E4%B8%BB%E5%AE%B0%E5%B9%B4%E7%95%AA3%E5%BC%80%E6%92%AD) — 821.4万
45. [林俊杰为王昭君重唱江南](https://www.douyin.com/search/%E6%9E%97%E4%BF%8A%E6%9D%B0%E4%B8%BA%E7%8E%8B%E6%98%AD%E5%90%9B%E9%87%8D%E5%94%B1%E6%B1%9F%E5%8D%97) — 819.7万
46. [短剧界迎来最权威的年终总结](https://www.douyin.com/search/%E7%9F%AD%E5%89%A7%E7%95%8C%E8%BF%8E%E6%9D%A5%E6%9C%80%E6%9D%83%E5%A8%81%E7%9A%84%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) — 804.4万
47. [奶呼呼零食大赏](https://www.douyin.com/search/%E5%A5%B6%E5%91%BC%E5%91%BC%E9%9B%B6%E9%A3%9F%E5%A4%A7%E8%B5%8F) — 802.7万
48. [娄艺潇古早感妆造梦回胡一菲](https://www.douyin.com/search/%E5%A8%84%E8%89%BA%E6%BD%87%E5%8F%A4%E6%97%A9%E6%84%9F%E5%A6%86%E9%80%A0%E6%A2%A6%E5%9B%9E%E8%83%A1%E4%B8%80%E8%8F%B2) — 802.1万
49. [新聊斋姥姥捏剑压迫感拉满](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E5%A7%A5%E5%A7%A5%E6%8D%8F%E5%89%91%E5%8E%8B%E8%BF%AB%E6%84%9F%E6%8B%89%E6%BB%A1) — 794.9万
50. [薛之谦周深台上互抢麦克风](https://www.douyin.com/search/%E8%96%9B%E4%B9%8B%E8%B0%A6%E5%91%A8%E6%B7%B1%E5%8F%B0%E4%B8%8A%E4%BA%92%E6%8A%A2%E9%BA%A6%E5%85%8B%E9%A3%8E) — 787.3万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-26.md)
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
