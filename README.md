# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-09 10:48**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [梁杰财案15岁女嫌犯面带微笑出庭](https://s.weibo.com/weibo?q=%23%E6%A2%81%E6%9D%B0%E8%B4%A2%E6%A1%8815%E5%B2%81%E5%A5%B3%E5%AB%8C%E7%8A%AF%E9%9D%A2%E5%B8%A6%E5%BE%AE%E7%AC%91%E5%87%BA%E5%BA%AD%23) — 177.2万 · 新
2. [人民日报就梁杰财遇袭身亡发文](https://s.weibo.com/weibo?q=%E4%BA%BA%E6%B0%91%E6%97%A5%E6%8A%A5%E5%B0%B1%E6%A2%81%E6%9D%B0%E8%B4%A2%E9%81%87%E8%A2%AD%E8%BA%AB%E4%BA%A1%E5%8F%91%E6%96%87) — 114.8万 · 新
3. [音乐平台疯狂收费的代价](https://s.weibo.com/weibo?q=%23%E9%9F%B3%E4%B9%90%E5%B9%B3%E5%8F%B0%E7%96%AF%E7%8B%82%E6%94%B6%E8%B4%B9%E7%9A%84%E4%BB%A3%E4%BB%B7%23) — 85.9万
4. [数说中国外贸动力澎湃](https://s.weibo.com/weibo?q=%23%E6%95%B0%E8%AF%B4%E4%B8%AD%E5%9B%BD%E5%A4%96%E8%B4%B8%E5%8A%A8%E5%8A%9B%E6%BE%8E%E6%B9%83%23) — 65.8万 · 新
5. [梁杰财家属要求不要前去慰问](https://s.weibo.com/weibo?q=%E6%A2%81%E6%9D%B0%E8%B4%A2%E5%AE%B6%E5%B1%9E%E8%A6%81%E6%B1%82%E4%B8%8D%E8%A6%81%E5%89%8D%E5%8E%BB%E6%85%B0%E9%97%AE) — 59.4万 · 热
6. [明年经济工作这些部署和你有关](https://s.weibo.com/weibo?q=%23%E6%98%8E%E5%B9%B4%E7%BB%8F%E6%B5%8E%E5%B7%A5%E4%BD%9C%E8%BF%99%E4%BA%9B%E9%83%A8%E7%BD%B2%E5%92%8C%E4%BD%A0%E6%9C%89%E5%85%B3%23) — 57.8万
7. [纽约又有2名亚裔遇袭](https://s.weibo.com/weibo?q=%23%E7%BA%BD%E7%BA%A6%E5%8F%88%E6%9C%892%E5%90%8D%E4%BA%9A%E8%A3%94%E9%81%87%E8%A2%AD%23) — 57万 · 热
8. [中国女性在日被殴打画面曝光](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E5%A5%B3%E6%80%A7%E5%9C%A8%E6%97%A5%E8%A2%AB%E6%AE%B4%E6%89%93%E7%94%BB%E9%9D%A2%E6%9B%9D%E5%85%89%23) — 46.5万
9. [萌马删微信这事被低估了](https://s.weibo.com/weibo?q=%E8%90%8C%E9%A9%AC%E5%88%A0%E5%BE%AE%E4%BF%A1%E8%BF%99%E4%BA%8B%E8%A2%AB%E4%BD%8E%E4%BC%B0%E4%BA%86) — 42.2万 · 热
10. [梁杰财母亲现状](https://s.weibo.com/weibo?q=%23%E6%A2%81%E6%9D%B0%E8%B4%A2%E6%AF%8D%E4%BA%B2%E7%8E%B0%E7%8A%B6%23) — 37.1万
11. [机票跌成地板价](https://s.weibo.com/weibo?q=%23%E6%9C%BA%E7%A5%A8%E8%B7%8C%E6%88%90%E5%9C%B0%E6%9D%BF%E4%BB%B7%23) — 36.9万
12. [小罗伯特唐尼想尽快来中国](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E7%BD%97%E4%BC%AF%E7%89%B9%E5%94%90%E5%B0%BC%E6%83%B3%E5%B0%BD%E5%BF%AB%E6%9D%A5%E4%B8%AD%E5%9B%BD%23) — 36.7万
13. [支颖 字节跳动](https://s.weibo.com/weibo?q=%E6%94%AF%E9%A2%96+%E5%AD%97%E8%8A%82%E8%B7%B3%E5%8A%A8) — 36万
14. [屋顶上的韩国人](https://s.weibo.com/weibo?q=%E5%B1%8B%E9%A1%B6%E4%B8%8A%E7%9A%84%E9%9F%A9%E5%9B%BD%E4%BA%BA) — 36万
15. [诚C](https://s.weibo.com/weibo?q=%E8%AF%9AC) — 35.6万
16. [现在就出发](https://s.weibo.com/weibo?q=%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%91) — 35.1万 · 综艺
17. [提醒在日本的中国公民注意安全](https://s.weibo.com/weibo?q=%E6%8F%90%E9%86%92%E5%9C%A8%E6%97%A5%E6%9C%AC%E7%9A%84%E4%B8%AD%E5%9B%BD%E5%85%AC%E6%B0%91%E6%B3%A8%E6%84%8F%E5%AE%89%E5%85%A8) — 34.8万
18. [什么校规容不下孩子多吃一碗米饭](https://s.weibo.com/weibo?q=%23%E4%BB%80%E4%B9%88%E6%A0%A1%E8%A7%84%E5%AE%B9%E4%B8%8D%E4%B8%8B%E5%AD%A9%E5%AD%90%E5%A4%9A%E5%90%83%E4%B8%80%E7%A2%97%E7%B1%B3%E9%A5%AD%23) — 34.3万 · 新
19. [多部门介入顺丰货到付款乱象](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E9%83%A8%E9%97%A8%E4%BB%8B%E5%85%A5%E9%A1%BA%E4%B8%B0%E8%B4%A7%E5%88%B0%E4%BB%98%E6%AC%BE%E4%B9%B1%E8%B1%A1%23) — 34.2万
20. [美国女子称13岁嫌犯只是想和朋友玩玩](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%9B%BD%E5%A5%B3%E5%AD%90%E7%A7%B013%E5%B2%81%E5%AB%8C%E7%8A%AF%E5%8F%AA%E6%98%AF%E6%83%B3%E5%92%8C%E6%9C%8B%E5%8F%8B%E7%8E%A9%E7%8E%A9%23) — 34.1万 · 新
21. [李雪琴曝陈昊宇朋友圈误伤田曦薇](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E9%9B%AA%E7%90%B4%E6%9B%9D%E9%99%88%E6%98%8A%E5%AE%87%E6%9C%8B%E5%8F%8B%E5%9C%88%E8%AF%AF%E4%BC%A4%E7%94%B0%E6%9B%A6%E8%96%87%23) — 34.1万 · 新
22. [文韬妻子佳佳说刚得知怀孕时很崩溃](https://s.weibo.com/weibo?q=%E6%96%87%E9%9F%AC%E5%A6%BB%E5%AD%90%E4%BD%B3%E4%BD%B3%E8%AF%B4%E5%88%9A%E5%BE%97%E7%9F%A5%E6%80%80%E5%AD%95%E6%97%B6%E5%BE%88%E5%B4%A9%E6%BA%83) — 33.7万
23. [钢铁侠演员疑似歧视亚裔](https://s.weibo.com/weibo?q=%23%E9%92%A2%E9%93%81%E4%BE%A0%E6%BC%94%E5%91%98%E7%96%91%E4%BC%BC%E6%AD%A7%E8%A7%86%E4%BA%9A%E8%A3%94%23) — 33.2万 · 盛典
24. [流浪地球3首支片段](https://s.weibo.com/weibo?q=%E6%B5%81%E6%B5%AA%E5%9C%B0%E7%90%833%E9%A6%96%E6%94%AF%E7%89%87%E6%AE%B5) — 33万 · 新
25. [戚薇直接用手捂住李承铉嘴不让亲](https://s.weibo.com/weibo?q=%23%E6%88%9A%E8%96%87%E7%9B%B4%E6%8E%A5%E7%94%A8%E6%89%8B%E6%8D%82%E4%BD%8F%E6%9D%8E%E6%89%BF%E9%93%89%E5%98%B4%E4%B8%8D%E8%AE%A9%E4%BA%B2%23) — 33万
26. [轩染 退役](https://s.weibo.com/weibo?q=%E8%BD%A9%E6%9F%93+%E9%80%80%E5%BD%B9) — 32.5万
27. [九成美胜诉了](https://s.weibo.com/weibo?q=%23%E4%B9%9D%E6%88%90%E7%BE%8E%E8%83%9C%E8%AF%89%E4%BA%86%23) — 32万 · 沸
28. [田栩宁工作室最新声明](https://s.weibo.com/weibo?q=%23%E7%94%B0%E6%A0%A9%E5%AE%81%E5%B7%A5%E4%BD%9C%E5%AE%A4%E6%9C%80%E6%96%B0%E5%A3%B0%E6%98%8E%23) — 31.7万 · 沸
29. [众星悼念梁杰财](https://s.weibo.com/weibo?q=%23%E4%BC%97%E6%98%9F%E6%82%BC%E5%BF%B5%E6%A2%81%E6%9D%B0%E8%B4%A2%23) — 31.6万
30. [小米汽车销量只报整数](https://s.weibo.com/weibo?q=%E5%B0%8F%E7%B1%B3%E6%B1%BD%E8%BD%A6%E9%94%80%E9%87%8F%E5%8F%AA%E6%8A%A5%E6%95%B4%E6%95%B0) — 30.2万 · 新
31. [流浪地球3](https://s.weibo.com/weibo?q=%E6%B5%81%E6%B5%AA%E5%9C%B0%E7%90%833) — 28.8万 · 新
32. [王者荣耀年限皮肤泄露](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80%E5%B9%B4%E9%99%90%E7%9A%AE%E8%82%A4%E6%B3%84%E9%9C%B2%23) — 28.6万
33. [美国歌手发推污蔑梁杰财](https://s.weibo.com/weibo?q=%E7%BE%8E%E5%9B%BD%E6%AD%8C%E6%89%8B%E5%8F%91%E6%8E%A8%E6%B1%A1%E8%94%91%E6%A2%81%E6%9D%B0%E8%B4%A2) — 28万 · 热
34. [谷爱凌为梁杰财捐款111111美元](https://s.weibo.com/weibo?q=%23%E8%B0%B7%E7%88%B1%E5%87%8C%E4%B8%BA%E6%A2%81%E6%9D%B0%E8%B4%A2%E6%8D%90%E6%AC%BE111111%E7%BE%8E%E5%85%83%23) — 27.4万 · 新
35. [十年前喜茶40一杯排队两小时](https://s.weibo.com/weibo?q=%E5%8D%81%E5%B9%B4%E5%89%8D%E5%96%9C%E8%8C%B640%E4%B8%80%E6%9D%AF%E6%8E%92%E9%98%9F%E4%B8%A4%E5%B0%8F%E6%97%B6) — 27.2万 · 热
36. [佟丽娅儿子朵朵减肥成功](https://s.weibo.com/weibo?q=%23%E4%BD%9F%E4%B8%BD%E5%A8%85%E5%84%BF%E5%AD%90%E6%9C%B5%E6%9C%B5%E5%87%8F%E8%82%A5%E6%88%90%E5%8A%9F%23) — 26.7万 · 热
37. [颖儿付辛博结婚这么久还像热恋期一样](https://s.weibo.com/weibo?q=%23%E9%A2%96%E5%84%BF%E4%BB%98%E8%BE%9B%E5%8D%9A%E7%BB%93%E5%A9%9A%E8%BF%99%E4%B9%88%E4%B9%85%E8%BF%98%E5%83%8F%E7%83%AD%E6%81%8B%E6%9C%9F%E4%B8%80%E6%A0%B7%23) — 26.2万 · 新
38. [沈佳润是真正在韩国出道了的爱豆](https://s.weibo.com/weibo?q=%23%E6%B2%88%E4%BD%B3%E6%B6%A6%E6%98%AF%E7%9C%9F%E6%AD%A3%E5%9C%A8%E9%9F%A9%E5%9B%BD%E5%87%BA%E9%81%93%E4%BA%86%E7%9A%84%E7%88%B1%E8%B1%86%23) — 26.1万
39. [华裔店主掏枪闹事者秒冷静](https://s.weibo.com/weibo?q=%E5%8D%8E%E8%A3%94%E5%BA%97%E4%B8%BB%E6%8E%8F%E6%9E%AA%E9%97%B9%E4%BA%8B%E8%80%85%E7%A7%92%E5%86%B7%E9%9D%99) — 26万 · 新
40. [田栩宁方公布与九成美三案判决结果](https://s.weibo.com/weibo?q=%E7%94%B0%E6%A0%A9%E5%AE%81%E6%96%B9%E5%85%AC%E5%B8%83%E4%B8%8E%E4%B9%9D%E6%88%90%E7%BE%8E%E4%B8%89%E6%A1%88%E5%88%A4%E5%86%B3%E7%BB%93%E6%9E%9C) — 25.9万
41. [长沙独居女生停电总闸疑被拉](https://s.weibo.com/weibo?q=%E9%95%BF%E6%B2%99%E7%8B%AC%E5%B1%85%E5%A5%B3%E7%94%9F%E5%81%9C%E7%94%B5%E6%80%BB%E9%97%B8%E7%96%91%E8%A2%AB%E6%8B%89) — 25.8万 · 新
42. [肖战被AI盗脸](https://s.weibo.com/weibo?q=%23%E8%82%96%E6%88%98%E8%A2%ABAI%E7%9B%97%E8%84%B8%23) — 25.6万
43. [后会友期](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F) — 25.5万 · 综艺
44. [佟丽娅给朵朵用降低食欲的碗](https://s.weibo.com/weibo?q=%23%E4%BD%9F%E4%B8%BD%E5%A8%85%E7%BB%99%E6%9C%B5%E6%9C%B5%E7%94%A8%E9%99%8D%E4%BD%8E%E9%A3%9F%E6%AC%B2%E7%9A%84%E7%A2%97%23) — 25.4万 · 热
45. [红果十亿日活靠善恶有报](https://s.weibo.com/weibo?q=%E7%BA%A2%E6%9E%9C%E5%8D%81%E4%BA%BF%E6%97%A5%E6%B4%BB%E9%9D%A0%E5%96%84%E6%81%B6%E6%9C%89%E6%8A%A5) — 25.1万 · 新
46. [在日殴打中国女子嫌疑人挂帮扶标识](https://s.weibo.com/weibo?q=%23%E5%9C%A8%E6%97%A5%E6%AE%B4%E6%89%93%E4%B8%AD%E5%9B%BD%E5%A5%B3%E5%AD%90%E5%AB%8C%E7%96%91%E4%BA%BA%E6%8C%82%E5%B8%AE%E6%89%B6%E6%A0%87%E8%AF%86%23) — 24.9万 · 新
47. [众星悼念纽约遇害华人厨师](https://s.weibo.com/weibo?q=%23%E4%BC%97%E6%98%9F%E6%82%BC%E5%BF%B5%E7%BA%BD%E7%BA%A6%E9%81%87%E5%AE%B3%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%23) — 24.8万 · 新
48. [黄景瑜看王楚然的眼神不像演的](https://s.weibo.com/weibo?q=%23%E9%BB%84%E6%99%AF%E7%91%9C%E7%9C%8B%E7%8E%8B%E6%A5%9A%E7%84%B6%E7%9A%84%E7%9C%BC%E7%A5%9E%E4%B8%8D%E5%83%8F%E6%BC%94%E7%9A%84%23) — 22.6万
49. [看懂肾脏发出的求救信号](https://s.weibo.com/weibo?q=%23%E7%9C%8B%E6%87%82%E8%82%BE%E8%84%8F%E5%8F%91%E5%87%BA%E7%9A%84%E6%B1%82%E6%95%91%E4%BF%A1%E5%8F%B7%23) — 20.9万
50. [难怪柠萌老总一直感谢肖战](https://s.weibo.com/weibo?q=%23%E9%9A%BE%E6%80%AA%E6%9F%A0%E8%90%8C%E8%80%81%E6%80%BB%E4%B8%80%E7%9B%B4%E6%84%9F%E8%B0%A2%E8%82%96%E6%88%98%23) — 20.2万 · 剧集

### 抖音

1. [王者荣耀回应皮肤被泄露事件](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80%E5%9B%9E%E5%BA%94%E7%9A%AE%E8%82%A4%E8%A2%AB%E6%B3%84%E9%9C%B2%E4%BA%8B%E4%BB%B6) — 1211.2万
2. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 1210.5万
3. [前11月货物贸易进出口增长20.8%](https://www.douyin.com/search/%E5%89%8D11%E6%9C%88%E8%B4%A7%E7%89%A9%E8%B4%B8%E6%98%93%E8%BF%9B%E5%87%BA%E5%8F%A3%E5%A2%9E%E9%95%BF20.8%25) — 1162.8万
4. [我国持续推进高水平对外开放](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E6%8C%81%E7%BB%AD%E6%8E%A8%E8%BF%9B%E9%AB%98%E6%B0%B4%E5%B9%B3%E5%AF%B9%E5%A4%96%E5%BC%80%E6%94%BE) — 1131.9万
5. [欧冠巴萨vs曼城](https://www.douyin.com/search/%E6%AC%A7%E5%86%A0%E5%B7%B4%E8%90%A8vs%E6%9B%BC%E5%9F%8E) — 1101.1万
6. [拜仁3:5不敌布拉格斯拉维亚](https://www.douyin.com/search/%E6%8B%9C%E4%BB%813:5%E4%B8%8D%E6%95%8C%E5%B8%83%E6%8B%89%E6%A0%BC%E6%96%AF%E6%8B%89%E7%BB%B4%E4%BA%9A) — 1099.9万
7. [苹果糖成新晋热门甜品](https://www.douyin.com/search/%E8%8B%B9%E6%9E%9C%E7%B3%96%E6%88%90%E6%96%B0%E6%99%8B%E7%83%AD%E9%97%A8%E7%94%9C%E5%93%81) — 1039.1万
8. [TE VIT对阵JDG GEN](https://www.douyin.com/search/TE%20VIT%E5%AF%B9%E9%98%B5JDG%20GEN) — 1039万
9. [巴萨2:1曼城](https://www.douyin.com/search/%E5%B7%B4%E8%90%A82:1%E6%9B%BC%E5%9F%8E) — 1032.9万
10. [单县鸡汤羊油饼烟火气十足](https://www.douyin.com/search/%E5%8D%95%E5%8E%BF%E9%B8%A1%E6%B1%A4%E7%BE%8A%E6%B2%B9%E9%A5%BC%E7%83%9F%E7%81%AB%E6%B0%94%E5%8D%81%E8%B6%B3) — 923.6万
11. [情侣羽绒服OOTD](https://www.douyin.com/search/%E6%83%85%E4%BE%A3%E7%BE%BD%E7%BB%92%E6%9C%8DOOTD) — 920.5万
12. [WTT香港总决赛今日开赛](https://www.douyin.com/search/WTT%E9%A6%99%E6%B8%AF%E6%80%BB%E5%86%B3%E8%B5%9B%E4%BB%8A%E6%97%A5%E5%BC%80%E8%B5%9B) — 918.3万
13. [杨瀚森有望13日对阵老鹰复出](https://www.douyin.com/search/%E6%9D%A8%E7%80%9A%E6%A3%AE%E6%9C%89%E6%9C%9B13%E6%97%A5%E5%AF%B9%E9%98%B5%E8%80%81%E9%B9%B0%E5%A4%8D%E5%87%BA) — 916.9万
14. [2026我的旅途之最](https://www.douyin.com/search/2026%E6%88%91%E7%9A%84%E6%97%85%E9%80%94%E4%B9%8B%E6%9C%80) — 913.2万
15. [山东聊城10多万居民被延误供暖](https://www.douyin.com/search/%E5%B1%B1%E4%B8%9C%E8%81%8A%E5%9F%8E10%E5%A4%9A%E4%B8%87%E5%B1%85%E6%B0%91%E8%A2%AB%E5%BB%B6%E8%AF%AF%E4%BE%9B%E6%9A%96) — 912.1万
16. [热爱生活的人永远闪闪发光](https://www.douyin.com/search/%E7%83%AD%E7%88%B1%E7%94%9F%E6%B4%BB%E7%9A%84%E4%BA%BA%E6%B0%B8%E8%BF%9C%E9%97%AA%E9%97%AA%E5%8F%91%E5%85%89) — 911.8万
17. [许昕这把给甲亢哥整懵了](https://www.douyin.com/search/%E8%AE%B8%E6%98%95%E8%BF%99%E6%8A%8A%E7%BB%99%E7%94%B2%E4%BA%A2%E5%93%A5%E6%95%B4%E6%87%B5%E4%BA%86) — 910.4万
18. [曼联1:1莱比锡](https://www.douyin.com/search/%E6%9B%BC%E8%81%941:1%E8%8E%B1%E6%AF%94%E9%94%A1) — 892.8万
19. [甲亢哥和陈泽一起吃饭](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%92%8C%E9%99%88%E6%B3%BD%E4%B8%80%E8%B5%B7%E5%90%83%E9%A5%AD) — 889.8万
20. [教师版七天](https://www.douyin.com/search/%E6%95%99%E5%B8%88%E7%89%88%E4%B8%83%E5%A4%A9) — 887.4万
21. [潮汕XL版鱼丸名不虚传](https://www.douyin.com/search/%E6%BD%AE%E6%B1%95XL%E7%89%88%E9%B1%BC%E4%B8%B8%E5%90%8D%E4%B8%8D%E8%99%9A%E4%BC%A0) — 882.8万
22. [郭朴巴黎赛场复刻星爷名场面](https://www.douyin.com/search/%E9%83%AD%E6%9C%B4%E5%B7%B4%E9%BB%8E%E8%B5%9B%E5%9C%BA%E5%A4%8D%E5%88%BB%E6%98%9F%E7%88%B7%E5%90%8D%E5%9C%BA%E9%9D%A2) — 876.6万
23. [三角洲更新前瞻](https://www.douyin.com/search/%E4%B8%89%E8%A7%92%E6%B4%B2%E6%9B%B4%E6%96%B0%E5%89%8D%E7%9E%BB) — 827.3万
24. [我忘了我一年多在干嘛](https://www.douyin.com/search/%E6%88%91%E5%BF%98%E4%BA%86%E6%88%91%E4%B8%80%E5%B9%B4%E5%A4%9A%E5%9C%A8%E5%B9%B2%E5%98%9B) — 782.3万
25. [甲亢哥和台灯PK后空翻](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%92%8C%E5%8F%B0%E7%81%AFPK%E5%90%8E%E7%A9%BA%E7%BF%BB) — 781.7万
26. [特朗普回应梁杰财案：凶手是禽兽](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E5%9B%9E%E5%BA%94%E6%A2%81%E6%9D%B0%E8%B4%A2%E6%A1%88%EF%BC%9A%E5%87%B6%E6%89%8B%E6%98%AF%E7%A6%BD%E5%85%BD) — 779.7万
27. [甲亢哥直播为西湖醋鱼正名](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E7%9B%B4%E6%92%AD%E4%B8%BA%E8%A5%BF%E6%B9%96%E9%86%8B%E9%B1%BC%E6%AD%A3%E5%90%8D) — 778.1万
28. [冷都女穿搭精髓是一双靴子](https://www.douyin.com/search/%E5%86%B7%E9%83%BD%E5%A5%B3%E7%A9%BF%E6%90%AD%E7%B2%BE%E9%AB%93%E6%98%AF%E4%B8%80%E5%8F%8C%E9%9D%B4%E5%AD%90) — 778.1万
29. [赶上了暴力长开的末班车](https://www.douyin.com/search/%E8%B5%B6%E4%B8%8A%E4%BA%86%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80%E7%9A%84%E6%9C%AB%E7%8F%AD%E8%BD%A6) — 777.8万
30. [牙克石糖葫芦树开启宠客模式](https://www.douyin.com/search/%E7%89%99%E5%85%8B%E7%9F%B3%E7%B3%96%E8%91%AB%E8%8A%A6%E6%A0%91%E5%BC%80%E5%90%AF%E5%AE%A0%E5%AE%A2%E6%A8%A1%E5%BC%8F) — 777.4万
31. [HYBE公布NewJeans后续发展安排](https://www.douyin.com/search/HYBE%E5%85%AC%E5%B8%83NewJeans%E5%90%8E%E7%BB%AD%E5%8F%91%E5%B1%95%E5%AE%89%E6%8E%92) — 776.8万
32. [拍下我城市的第一场雪](https://www.douyin.com/search/%E6%8B%8D%E4%B8%8B%E6%88%91%E5%9F%8E%E5%B8%82%E7%9A%84%E7%AC%AC%E4%B8%80%E5%9C%BA%E9%9B%AA) — 776万
33. [家乡这口非遗把我香迷糊了](https://www.douyin.com/search/%E5%AE%B6%E4%B9%A1%E8%BF%99%E5%8F%A3%E9%9D%9E%E9%81%97%E6%8A%8A%E6%88%91%E9%A6%99%E8%BF%B7%E7%B3%8A%E4%BA%86) — 775.2万
34. [甲亢哥闪现杭州](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E9%97%AA%E7%8E%B0%E6%9D%AD%E5%B7%9E) — 775万
35. [乔杉赶上了神图单发的潮流](https://www.douyin.com/search/%E4%B9%94%E6%9D%89%E8%B5%B6%E4%B8%8A%E4%BA%86%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91%E7%9A%84%E6%BD%AE%E6%B5%81) — 774.2万
36. [此刻的生活越气越想看](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E8%B6%8A%E6%B0%94%E8%B6%8A%E6%83%B3%E7%9C%8B) — 774.1万
37. [一张大头贴解锁我的百变造型](https://www.douyin.com/search/%E4%B8%80%E5%BC%A0%E5%A4%A7%E5%A4%B4%E8%B4%B4%E8%A7%A3%E9%94%81%E6%88%91%E7%9A%84%E7%99%BE%E5%8F%98%E9%80%A0%E5%9E%8B) — 773.8万
38. [电影见春天定档12月31日](https://www.douyin.com/search/%E7%94%B5%E5%BD%B1%E8%A7%81%E6%98%A5%E5%A4%A9%E5%AE%9A%E6%A1%A312%E6%9C%8831%E6%97%A5) — 773.7万
39. [锐评复联5战力排名从夯到拉](https://www.douyin.com/search/%E9%94%90%E8%AF%84%E5%A4%8D%E8%81%945%E6%88%98%E5%8A%9B%E6%8E%92%E5%90%8D%E4%BB%8E%E5%A4%AF%E5%88%B0%E6%8B%89) — 773.6万
40. [这些百万点赞的神图单发太权威了](https://www.douyin.com/search/%E8%BF%99%E4%BA%9B%E7%99%BE%E4%B8%87%E7%82%B9%E8%B5%9E%E7%9A%84%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91%E5%A4%AA%E6%9D%83%E5%A8%81%E4%BA%86) — 773.5万
41. [我想说明年一定会好](https://www.douyin.com/search/%E6%88%91%E6%83%B3%E8%AF%B4%E6%98%8E%E5%B9%B4%E4%B8%80%E5%AE%9A%E4%BC%9A%E5%A5%BD) — 773.5万
42. [云初令小姑子竟是老公前妻](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E5%B0%8F%E5%A7%91%E5%AD%90%E7%AB%9F%E6%98%AF%E8%80%81%E5%85%AC%E5%89%8D%E5%A6%BB) — 773.5万
43. [新聊斋定档1216](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E5%AE%9A%E6%A1%A31216) — 773.4万
44. [给老友的三行废话](https://www.douyin.com/search/%E7%BB%99%E8%80%81%E5%8F%8B%E7%9A%84%E4%B8%89%E8%A1%8C%E5%BA%9F%E8%AF%9D) — 772.5万
45. [甲亢哥与田一名合唱](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E4%B8%8E%E7%94%B0%E4%B8%80%E5%90%8D%E5%90%88%E5%94%B1) — 772.5万
46. [一张褪色的照片](https://www.douyin.com/search/%E4%B8%80%E5%BC%A0%E8%A4%AA%E8%89%B2%E7%9A%84%E7%85%A7%E7%89%87) — 772.4万
47. [听东北说唱二十岁和淀粉肠](https://www.douyin.com/search/%E5%90%AC%E4%B8%9C%E5%8C%97%E8%AF%B4%E5%94%B1%E4%BA%8C%E5%8D%81%E5%B2%81%E5%92%8C%E6%B7%80%E7%B2%89%E8%82%A0) — 772.4万
48. [雪花多舍不得冬天](https://www.douyin.com/search/%E9%9B%AA%E8%8A%B1%E5%A4%9A%E8%88%8D%E4%B8%8D%E5%BE%97%E5%86%AC%E5%A4%A9) — 772.3万
49. [一张图测试你的命定职业](https://www.douyin.com/search/%E4%B8%80%E5%BC%A0%E5%9B%BE%E6%B5%8B%E8%AF%95%E4%BD%A0%E7%9A%84%E5%91%BD%E5%AE%9A%E8%81%8C%E4%B8%9A) — 771.8万
50. [最近掉发好严重](https://www.douyin.com/search/%E6%9C%80%E8%BF%91%E6%8E%89%E5%8F%91%E5%A5%BD%E4%B8%A5%E9%87%8D) — 771.8万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-09.md)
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
