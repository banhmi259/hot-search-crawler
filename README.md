# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-27 14:37**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [小狗车库被碾死主人称赔钱没多大意义](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E7%8B%97%E8%BD%A6%E5%BA%93%E8%A2%AB%E7%A2%BE%E6%AD%BB%E4%B8%BB%E4%BA%BA%E7%A7%B0%E8%B5%94%E9%92%B1%E6%B2%A1%E5%A4%9A%E5%A4%A7%E6%84%8F%E4%B9%89%23) — 113.5万
2. [幽门螺杆菌致癌量排名第一](https://s.weibo.com/weibo?q=%23%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%E8%87%B4%E7%99%8C%E9%87%8F%E6%8E%92%E5%90%8D%E7%AC%AC%E4%B8%80%23) — 107.3万
3. [TES宣布JackeyLove离队](https://s.weibo.com/weibo?q=%23TES%E5%AE%A3%E5%B8%83JackeyLove%E7%A6%BB%E9%98%9F%23) — 83万
4. [我国近一半人感染幽门螺杆菌](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%9B%BD%E8%BF%91%E4%B8%80%E5%8D%8A%E4%BA%BA%E6%84%9F%E6%9F%93%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%23) — 77.5万
5. [以智能制造激活工业新动能](https://s.weibo.com/weibo?q=%23%E4%BB%A5%E6%99%BA%E8%83%BD%E5%88%B6%E9%80%A0%E6%BF%80%E6%B4%BB%E5%B7%A5%E4%B8%9A%E6%96%B0%E5%8A%A8%E8%83%BD%23) — 75.2万
6. [郑合惠子任宥纶吵着吵着亲上了](https://s.weibo.com/weibo?q=%23%E9%83%91%E5%90%88%E6%83%A0%E5%AD%90%E4%BB%BB%E5%AE%A5%E7%BA%B6%E5%90%B5%E7%9D%80%E5%90%B5%E7%9D%80%E4%BA%B2%E4%B8%8A%E4%BA%86%23) — 74.5万 · 热
7. [马斯克预测2035工作成爱好](https://s.weibo.com/weibo?q=%E9%A9%AC%E6%96%AF%E5%85%8B%E9%A2%84%E6%B5%8B2035%E5%B7%A5%E4%BD%9C%E6%88%90%E7%88%B1%E5%A5%BD) — 74.1万 · 新
8. [文吉儿嘴型被分析后涨粉4000](https://s.weibo.com/weibo?q=%E6%96%87%E5%90%89%E5%84%BF%E5%98%B4%E5%9E%8B%E8%A2%AB%E5%88%86%E6%9E%90%E5%90%8E%E6%B6%A8%E7%B2%894000) — 73.4万 · 热
9. [多项硬核举措托稳经济](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E9%A1%B9%E7%A1%AC%E6%A0%B8%E4%B8%BE%E6%8E%AA%E6%89%98%E7%A8%B3%E7%BB%8F%E6%B5%8E%23) — 63.3万
10. [买短途高铁蹭商务座饭将成历史](https://s.weibo.com/weibo?q=%23%E4%B9%B0%E7%9F%AD%E9%80%94%E9%AB%98%E9%93%81%E8%B9%AD%E5%95%86%E5%8A%A1%E5%BA%A7%E9%A5%AD%E5%B0%86%E6%88%90%E5%8E%86%E5%8F%B2%23) — 36.3万
11. [鲜牛肉43元一斤卤好只卖39块9](https://s.weibo.com/weibo?q=%23%E9%B2%9C%E7%89%9B%E8%82%8943%E5%85%83%E4%B8%80%E6%96%A4%E5%8D%A4%E5%A5%BD%E5%8F%AA%E5%8D%9639%E5%9D%979%23) — 30.1万 · 新
12. [百万主播被家暴第二天照样化妆开播](https://s.weibo.com/weibo?q=%23%E7%99%BE%E4%B8%87%E4%B8%BB%E6%92%AD%E8%A2%AB%E5%AE%B6%E6%9A%B4%E7%AC%AC%E4%BA%8C%E5%A4%A9%E7%85%A7%E6%A0%B7%E5%8C%96%E5%A6%86%E5%BC%80%E6%92%AD%23) — 28.7万
13. [DeepSeek Harness](https://s.weibo.com/weibo?q=DeepSeek+Harness) — 28.4万
14. [请原地结婚](https://s.weibo.com/weibo?q=%E8%AF%B7%E5%8E%9F%E5%9C%B0%E7%BB%93%E5%A9%9A) — 28万 · 综艺
15. [曝孙怡吴宜泽恋情](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%AD%99%E6%80%A1%E5%90%B4%E5%AE%9C%E6%B3%BD%E6%81%8B%E6%83%85%23) — 27.5万 · 热
16. [董子健 吴宜泽](https://s.weibo.com/weibo?q=%E8%91%A3%E5%AD%90%E5%81%A5+%E5%90%B4%E5%AE%9C%E6%B3%BD) — 27.1万 · 热
17. [女子吐槽怀孕32周地铁无人让座](https://s.weibo.com/weibo?q=%E5%A5%B3%E5%AD%90%E5%90%90%E6%A7%BD%E6%80%80%E5%AD%9532%E5%91%A8%E5%9C%B0%E9%93%81%E6%97%A0%E4%BA%BA%E8%AE%A9%E5%BA%A7) — 26.7万 · 新
18. [曾辉曾因自卑主动和韩雨彤断联](https://s.weibo.com/weibo?q=%23%E6%9B%BE%E8%BE%89%E6%9B%BE%E5%9B%A0%E8%87%AA%E5%8D%91%E4%B8%BB%E5%8A%A8%E5%92%8C%E9%9F%A9%E9%9B%A8%E5%BD%A4%E6%96%AD%E8%81%94%23) — 26.3万 · 综艺
19. [吴宜泽 手表落你房间了](https://s.weibo.com/weibo?q=%E5%90%B4%E5%AE%9C%E6%B3%BD+%E6%89%8B%E8%A1%A8%E8%90%BD%E4%BD%A0%E6%88%BF%E9%97%B4%E4%BA%86) — 26.1万
20. [感觉孙怡马上又要发文让吴宜泽滚了](https://s.weibo.com/weibo?q=%23%E6%84%9F%E8%A7%89%E5%AD%99%E6%80%A1%E9%A9%AC%E4%B8%8A%E5%8F%88%E8%A6%81%E5%8F%91%E6%96%87%E8%AE%A9%E5%90%B4%E5%AE%9C%E6%B3%BD%E6%BB%9A%E4%BA%86%23) — 25.5万 · 新
21. [郑合惠子任宥纶得知恋情曝光的反应](https://s.weibo.com/weibo?q=%23%E9%83%91%E5%90%88%E6%83%A0%E5%AD%90%E4%BB%BB%E5%AE%A5%E7%BA%B6%E5%BE%97%E7%9F%A5%E6%81%8B%E6%83%85%E6%9B%9D%E5%85%89%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 25.3万 · 综艺
22. [王者农家乐元旦特辑官宣](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E8%80%85%E5%86%9C%E5%AE%B6%E4%B9%90%E5%85%83%E6%97%A6%E7%89%B9%E8%BE%91%E5%AE%98%E5%AE%A3%23) — 24.9万 · 新
23. [游客坐悬空石拍照脚下是万丈深渊](https://s.weibo.com/weibo?q=%23%E6%B8%B8%E5%AE%A2%E5%9D%90%E6%82%AC%E7%A9%BA%E7%9F%B3%E6%8B%8D%E7%85%A7%E8%84%9A%E4%B8%8B%E6%98%AF%E4%B8%87%E4%B8%88%E6%B7%B1%E6%B8%8A%23) — 22.5万 · 新
24. [日本网友被中国人背诗震住了](https://s.weibo.com/weibo?q=%E6%97%A5%E6%9C%AC%E7%BD%91%E5%8F%8B%E8%A2%AB%E4%B8%AD%E5%9B%BD%E4%BA%BA%E8%83%8C%E8%AF%97%E9%9C%87%E4%BD%8F%E4%BA%86) — 21.2万 · 新
25. [多家银企直联账户遭AI攻击](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E5%AE%B6%E9%93%B6%E4%BC%81%E7%9B%B4%E8%81%94%E8%B4%A6%E6%88%B7%E9%81%ADAI%E6%94%BB%E5%87%BB%23) — 20.4万
26. [多纳鲁马连场超巨失误](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E7%BA%B3%E9%B2%81%E9%A9%AC%E8%BF%9E%E5%9C%BA%E8%B6%85%E5%B7%A8%E5%A4%B1%E8%AF%AF%23) — 20.3万 · 新
27. [王楚然 金晨](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E7%84%B6+%E9%87%91%E6%99%A8) — 20.3万 · 新
28. [现在就出发 资源位](https://s.weibo.com/weibo?q=%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%91+%E8%B5%84%E6%BA%90%E4%BD%8D) — 20.1万 · 综艺
29. [36岁百万粉丝网红小李教练心梗去世](https://s.weibo.com/weibo?q=%2336%E5%B2%81%E7%99%BE%E4%B8%87%E7%B2%89%E4%B8%9D%E7%BD%91%E7%BA%A2%E5%B0%8F%E6%9D%8E%E6%95%99%E7%BB%83%E5%BF%83%E6%A2%97%E5%8E%BB%E4%B8%96%23) — 20.1万 · 新
30. [科学家发现幽门螺杆菌天然抗体](https://s.weibo.com/weibo?q=%23%E7%A7%91%E5%AD%A6%E5%AE%B6%E5%8F%91%E7%8E%B0%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%E5%A4%A9%E7%84%B6%E6%8A%97%E4%BD%93%23) — 20.1万
31. [华晨宇肋骨摔断了](https://s.weibo.com/weibo?q=%E5%8D%8E%E6%99%A8%E5%AE%87%E8%82%8B%E9%AA%A8%E6%91%94%E6%96%AD%E4%BA%86) — 19.8万 · 热
32. [厉娜 唱功](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C+%E5%94%B1%E5%8A%9F) — 19.5万 · 演出
33. [白小纯杂志退单16744份](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%9D%82%E5%BF%97%E9%80%80%E5%8D%9516744%E4%BB%BD) — 19.3万
34. [39.9元一斤卤牛肉竟是纯猪肉](https://s.weibo.com/weibo?q=%2339.9%E5%85%83%E4%B8%80%E6%96%A4%E5%8D%A4%E7%89%9B%E8%82%89%E7%AB%9F%E6%98%AF%E7%BA%AF%E7%8C%AA%E8%82%89%23) — 19.2万
35. [古巴已进入备战状态](https://s.weibo.com/weibo?q=%23%E5%8F%A4%E5%B7%B4%E5%B7%B2%E8%BF%9B%E5%85%A5%E5%A4%87%E6%88%98%E7%8A%B6%E6%80%81%23) — 19.2万
36. [凌晨到男友门外语音被拒听到女生笑](https://s.weibo.com/weibo?q=%E5%87%8C%E6%99%A8%E5%88%B0%E7%94%B7%E5%8F%8B%E9%97%A8%E5%A4%96%E8%AF%AD%E9%9F%B3%E8%A2%AB%E6%8B%92%E5%90%AC%E5%88%B0%E5%A5%B3%E7%94%9F%E7%AC%91) — 19.1万 · 新
37. [虹桥机场千余叫车仅35名司机](https://s.weibo.com/weibo?q=%23%E8%99%B9%E6%A1%A5%E6%9C%BA%E5%9C%BA%E5%8D%83%E4%BD%99%E5%8F%AB%E8%BD%A6%E4%BB%8535%E5%90%8D%E5%8F%B8%E6%9C%BA%23) — 18.7万 · 热
38. [刘德华蹲下的时候两次看向工作台](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%BE%B7%E5%8D%8E%E8%B9%B2%E4%B8%8B%E7%9A%84%E6%97%B6%E5%80%99%E4%B8%A4%E6%AC%A1%E7%9C%8B%E5%90%91%E5%B7%A5%E4%BD%9C%E5%8F%B0%23) — 18.6万 · 演出
39. [一个综艺咋闹成这样了](https://s.weibo.com/weibo?q=%23%E4%B8%80%E4%B8%AA%E7%BB%BC%E8%89%BA%E5%92%8B%E9%97%B9%E6%88%90%E8%BF%99%E6%A0%B7%E4%BA%86%23) — 18.4万 · 热
40. [许飞深情人设争议](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E%E6%B7%B1%E6%83%85%E4%BA%BA%E8%AE%BE%E4%BA%89%E8%AE%AE) — 18.4万 · 新
41. [青稚调侃以后不缺果盘吃了](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E8%B0%83%E4%BE%83%E4%BB%A5%E5%90%8E%E4%B8%8D%E7%BC%BA%E6%9E%9C%E7%9B%98%E5%90%83%E4%BA%86%23) — 18.2万 · 热
42. [韩雨彤说和曾辉首次约会零肢体接触](https://s.weibo.com/weibo?q=%E9%9F%A9%E9%9B%A8%E5%BD%A4%E8%AF%B4%E5%92%8C%E6%9B%BE%E8%BE%89%E9%A6%96%E6%AC%A1%E7%BA%A6%E4%BC%9A%E9%9B%B6%E8%82%A2%E4%BD%93%E6%8E%A5%E8%A7%A6) — 17.1万 · 新
43. [迪士尼在逃公主道歉](https://s.weibo.com/weibo?q=%23%E8%BF%AA%E5%A3%AB%E5%B0%BC%E5%9C%A8%E9%80%83%E5%85%AC%E4%B8%BB%E9%81%93%E6%AD%89%23) — 16.6万 · 热
44. [徐艺洋剪完头发直接变黄子韬了](https://s.weibo.com/weibo?q=%23%E5%BE%90%E8%89%BA%E6%B4%8B%E5%89%AA%E5%AE%8C%E5%A4%B4%E5%8F%91%E7%9B%B4%E6%8E%A5%E5%8F%98%E9%BB%84%E5%AD%90%E9%9F%AC%E4%BA%86%23) — 16.6万
45. [老人被骗中奖9000万又被介绍去放羊](https://s.weibo.com/weibo?q=%23%E8%80%81%E4%BA%BA%E8%A2%AB%E9%AA%97%E4%B8%AD%E5%A5%969000%E4%B8%87%E5%8F%88%E8%A2%AB%E4%BB%8B%E7%BB%8D%E5%8E%BB%E6%94%BE%E7%BE%8A%23) — 15.7万
46. [美国文化衰败速度太快](https://s.weibo.com/weibo?q=%E7%BE%8E%E5%9B%BD%E6%96%87%E5%8C%96%E8%A1%B0%E8%B4%A5%E9%80%9F%E5%BA%A6%E5%A4%AA%E5%BF%AB) — 15.1万 · 新
47. [博主质疑林更新虞书欣澄清时机](https://s.weibo.com/weibo?q=%23%E5%8D%9A%E4%B8%BB%E8%B4%A8%E7%96%91%E6%9E%97%E6%9B%B4%E6%96%B0%E8%99%9E%E4%B9%A6%E6%AC%A3%E6%BE%84%E6%B8%85%E6%97%B6%E6%9C%BA%23) — 14.1万 · 新
48. [央视曝光网红零食配料表造假](https://s.weibo.com/weibo?q=%23%E5%A4%AE%E8%A7%86%E6%9B%9D%E5%85%89%E7%BD%91%E7%BA%A2%E9%9B%B6%E9%A3%9F%E9%85%8D%E6%96%99%E8%A1%A8%E9%80%A0%E5%81%87%23) — 14万
49. [曝iPhone20Pro四曲面屏](https://s.weibo.com/weibo?q=%E6%9B%9DiPhone20Pro%E5%9B%9B%E6%9B%B2%E9%9D%A2%E5%B1%8F) — 14万
50. [曝厉娜抽烟](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%8E%89%E5%A8%9C%E6%8A%BD%E7%83%9F%23) — 13.9万 · 新

### 抖音

1. [曼城2:1纽卡斯尔联](https://www.douyin.com/search/%E6%9B%BC%E5%9F%8E2:1%E7%BA%BD%E5%8D%A1%E6%96%AF%E5%B0%94%E8%81%94) — 1209.7万
2. [伊朗警告美国勿发动攻击](https://www.douyin.com/search/%E4%BC%8A%E6%9C%97%E8%AD%A6%E5%91%8A%E7%BE%8E%E5%9B%BD%E5%8B%BF%E5%8F%91%E5%8A%A8%E6%94%BB%E5%87%BB) — 1147.4万
3. [TES官宣JackeyLove离队](https://www.douyin.com/search/TES%E5%AE%98%E5%AE%A3JackeyLove%E7%A6%BB%E9%98%9F) — 1145.4万
4. [七部门出招给民企“撑腰”](https://www.douyin.com/search/%E4%B8%83%E9%83%A8%E9%97%A8%E5%87%BA%E6%8B%9B%E7%BB%99%E6%B0%91%E4%BC%81%E2%80%9C%E6%92%91%E8%85%B0%E2%80%9D) — 1139.2万
5. [俄乌停火结束恢复互袭](https://www.douyin.com/search/%E4%BF%84%E4%B9%8C%E5%81%9C%E7%81%AB%E7%BB%93%E6%9D%9F%E6%81%A2%E5%A4%8D%E4%BA%92%E8%A2%AD) — 1137.9万
6. [奶呼呼零食大赏](https://www.douyin.com/search/%E5%A5%B6%E5%91%BC%E5%91%BC%E9%9B%B6%E9%A3%9F%E5%A4%A7%E8%B5%8F) — 1133.4万
7. [庆祝2026的每一个时刻](https://www.douyin.com/search/%E5%BA%86%E7%A5%9D2026%E7%9A%84%E6%AF%8F%E4%B8%80%E4%B8%AA%E6%97%B6%E5%88%BB) — 1129.4万
8. [四川泸州地震](https://www.douyin.com/search/%E5%9B%9B%E5%B7%9D%E6%B3%B8%E5%B7%9E%E5%9C%B0%E9%9C%87) — 1126.3万
9. [2026年世界记住哪些中国词](https://www.douyin.com/search/2026%E5%B9%B4%E4%B8%96%E7%95%8C%E8%AE%B0%E4%BD%8F%E5%93%AA%E4%BA%9B%E4%B8%AD%E5%9B%BD%E8%AF%8D) — 1110.1万
10. [弗拉格41分率独行侠逆转太阳](https://www.douyin.com/search/%E5%BC%97%E6%8B%89%E6%A0%BC41%E5%88%86%E7%8E%87%E7%8B%AC%E8%A1%8C%E4%BE%A0%E9%80%86%E8%BD%AC%E5%A4%AA%E9%98%B3) — 1108.7万
11. [王楚钦2:1击败向鹏](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A62:1%E5%87%BB%E8%B4%A5%E5%90%91%E9%B9%8F) — 1075.4万
12. [浙BA宁海战胜台州](https://www.douyin.com/search/%E6%B5%99BA%E5%AE%81%E6%B5%B7%E6%88%98%E8%83%9C%E5%8F%B0%E5%B7%9E) — 1058.6万
13. [2027年公历与2021年完全重合](https://www.douyin.com/search/2027%E5%B9%B4%E5%85%AC%E5%8E%86%E4%B8%8E2021%E5%B9%B4%E5%AE%8C%E5%85%A8%E9%87%8D%E5%90%88) — 1053.9万
14. [交换一个被真心打动的时刻](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E4%B8%80%E4%B8%AA%E8%A2%AB%E7%9C%9F%E5%BF%83%E6%89%93%E5%8A%A8%E7%9A%84%E6%97%B6%E5%88%BB) — 1037.1万
15. [王楚钦梁靖崑2:1胜温瑞博向鹏](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A6%E6%A2%81%E9%9D%96%E5%B4%912:1%E8%83%9C%E6%B8%A9%E7%91%9E%E5%8D%9A%E5%90%91%E9%B9%8F) — 1036.2万
16. [北京首钢128:104胜广东东阳光](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E9%A6%96%E9%92%A2128:104%E8%83%9C%E5%B9%BF%E4%B8%9C%E4%B8%9C%E9%98%B3%E5%85%89) — 944.4万
17. [虎门半程马拉松开跑](https://www.douyin.com/search/%E8%99%8E%E9%97%A8%E5%8D%8A%E7%A8%8B%E9%A9%AC%E6%8B%89%E6%9D%BE%E5%BC%80%E8%B7%91) — 943.3万
18. [秋冬女生的年度风格穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%A5%B3%E7%94%9F%E7%9A%84%E5%B9%B4%E5%BA%A6%E9%A3%8E%E6%A0%BC%E7%A9%BF%E6%90%AD) — 943.3万
19. [掘金116:108战胜勇士](https://www.douyin.com/search/%E6%8E%98%E9%87%91116:108%E6%88%98%E8%83%9C%E5%8B%87%E5%A3%AB) — 936.3万
20. [小个子韩系跨年穿搭预备备](https://www.douyin.com/search/%E5%B0%8F%E4%B8%AA%E5%AD%90%E9%9F%A9%E7%B3%BB%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD%E9%A2%84%E5%A4%87%E5%A4%87) — 933.8万
21. [开拓者队记质疑杨瀚森出场安排](https://www.douyin.com/search/%E5%BC%80%E6%8B%93%E8%80%85%E9%98%9F%E8%AE%B0%E8%B4%A8%E7%96%91%E6%9D%A8%E7%80%9A%E6%A3%AE%E5%87%BA%E5%9C%BA%E5%AE%89%E6%8E%92) — 926.7万
22. [有关草莓的四个真相](https://www.douyin.com/search/%E6%9C%89%E5%85%B3%E8%8D%89%E8%8E%93%E7%9A%84%E5%9B%9B%E4%B8%AA%E7%9C%9F%E7%9B%B8) — 926.2万
23. [捷龙三号海上发射任务圆满成功](https://www.douyin.com/search/%E6%8D%B7%E9%BE%99%E4%B8%89%E5%8F%B7%E6%B5%B7%E4%B8%8A%E5%8F%91%E5%B0%84%E4%BB%BB%E5%8A%A1%E5%9C%86%E6%BB%A1%E6%88%90%E5%8A%9F) — 926万
24. [火影阳之力鸣人技能初爆料](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E9%98%B3%E4%B9%8B%E5%8A%9B%E9%B8%A3%E4%BA%BA%E6%8A%80%E8%83%BD%E5%88%9D%E7%88%86%E6%96%99) — 925.2万
25. [王楚钦谈奥运前心路历程](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A6%E8%B0%88%E5%A5%A5%E8%BF%90%E5%89%8D%E5%BF%83%E8%B7%AF%E5%8E%86%E7%A8%8B) — 924.8万
26. [北京地铁22号线发车](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E5%9C%B0%E9%93%8122%E5%8F%B7%E7%BA%BF%E5%8F%91%E8%BD%A6) — 922.8万
27. [王者荣耀瑶霜冬藏皮肤设计解析](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80%E7%91%B6%E9%9C%9C%E5%86%AC%E8%97%8F%E7%9A%AE%E8%82%A4%E8%AE%BE%E8%AE%A1%E8%A7%A3%E6%9E%90) — 920.9万
28. [陈伯王者全民狙击赛](https://www.douyin.com/search/%E9%99%88%E4%BC%AF%E7%8E%8B%E8%80%85%E5%85%A8%E6%B0%91%E7%8B%99%E5%87%BB%E8%B5%9B) — 919.7万
29. [“西安城墙没有老砖”不实](https://www.douyin.com/search/%E2%80%9C%E8%A5%BF%E5%AE%89%E5%9F%8E%E5%A2%99%E6%B2%A1%E6%9C%89%E8%80%81%E7%A0%96%E2%80%9D%E4%B8%8D%E5%AE%9E) — 918.1万
30. [青稚总决赛首日伤害贡献双第一](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E6%80%BB%E5%86%B3%E8%B5%9B%E9%A6%96%E6%97%A5%E4%BC%A4%E5%AE%B3%E8%B4%A1%E7%8C%AE%E5%8F%8C%E7%AC%AC%E4%B8%80) — 917.9万
31. [王嘉尔广州演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E5%B9%BF%E5%B7%9E%E6%BC%94%E5%94%B1%E4%BC%9A) — 914.9万
32. [开元名都酒店强制客人下载App](https://www.douyin.com/search/%E5%BC%80%E5%85%83%E5%90%8D%E9%83%BD%E9%85%92%E5%BA%97%E5%BC%BA%E5%88%B6%E5%AE%A2%E4%BA%BA%E4%B8%8B%E8%BD%BDApp) — 911.4万
33. [2026惠州马拉松正式开跑](https://www.douyin.com/search/2026%E6%83%A0%E5%B7%9E%E9%A9%AC%E6%8B%89%E6%9D%BE%E6%AD%A3%E5%BC%8F%E5%BC%80%E8%B7%91) — 911.1万
34. [那英与海来阿木合唱只要有你](https://www.douyin.com/search/%E9%82%A3%E8%8B%B1%E4%B8%8E%E6%B5%B7%E6%9D%A5%E9%98%BF%E6%9C%A8%E5%90%88%E5%94%B1%E5%8F%AA%E8%A6%81%E6%9C%89%E4%BD%A0) — 911万
35. [我问风我老没老 它说这样就挺好](https://www.douyin.com/search/%E6%88%91%E9%97%AE%E9%A3%8E%E6%88%91%E8%80%81%E6%B2%A1%E8%80%81%20%E5%AE%83%E8%AF%B4%E8%BF%99%E6%A0%B7%E5%B0%B1%E6%8C%BA%E5%A5%BD) — 909.4万
36. [24岁电竞选手Moyan突发脑出血](https://www.douyin.com/search/24%E5%B2%81%E7%94%B5%E7%AB%9E%E9%80%89%E6%89%8BMoyan%E7%AA%81%E5%8F%91%E8%84%91%E5%87%BA%E8%A1%80) — 907.8万
37. [NBA首次上演詹姆斯父子对决](https://www.douyin.com/search/NBA%E9%A6%96%E6%AC%A1%E4%B8%8A%E6%BC%94%E8%A9%B9%E5%A7%86%E6%96%AF%E7%88%B6%E5%AD%90%E5%AF%B9%E5%86%B3) — 905.7万
38. [2026玉林马拉松开跑](https://www.douyin.com/search/2026%E7%8E%89%E6%9E%97%E9%A9%AC%E6%8B%89%E6%9D%BE%E5%BC%80%E8%B7%91) — 901万
39. [喊赵春旭吃烙饼煎饼摊主回应](https://www.douyin.com/search/%E5%96%8A%E8%B5%B5%E6%98%A5%E6%97%AD%E5%90%83%E7%83%99%E9%A5%BC%E7%85%8E%E9%A5%BC%E6%91%8A%E4%B8%BB%E5%9B%9E%E5%BA%94) — 900.1万
40. [上学丑关我放学什么事](https://www.douyin.com/search/%E4%B8%8A%E5%AD%A6%E4%B8%91%E5%85%B3%E6%88%91%E6%94%BE%E5%AD%A6%E4%BB%80%E4%B9%88%E4%BA%8B) — 899.1万
41. [鲁西南谢厨礼有多讲究](https://www.douyin.com/search/%E9%B2%81%E8%A5%BF%E5%8D%97%E8%B0%A2%E5%8E%A8%E7%A4%BC%E6%9C%89%E5%A4%9A%E8%AE%B2%E7%A9%B6) — 890.1万
42. [蚊子单杀显卡是什么梗](https://www.douyin.com/search/%E8%9A%8A%E5%AD%90%E5%8D%95%E6%9D%80%E6%98%BE%E5%8D%A1%E6%98%AF%E4%BB%80%E4%B9%88%E6%A2%97) — 880.3万
43. [俄罗斯坠崖逃生博主感谢救命村民](https://www.douyin.com/search/%E4%BF%84%E7%BD%97%E6%96%AF%E5%9D%A0%E5%B4%96%E9%80%83%E7%94%9F%E5%8D%9A%E4%B8%BB%E6%84%9F%E8%B0%A2%E6%95%91%E5%91%BD%E6%9D%91%E6%B0%91) — 869万
44. [北极圈断暖断水普京质问俄官员](https://www.douyin.com/search/%E5%8C%97%E6%9E%81%E5%9C%88%E6%96%AD%E6%9A%96%E6%96%AD%E6%B0%B4%E6%99%AE%E4%BA%AC%E8%B4%A8%E9%97%AE%E4%BF%84%E5%AE%98%E5%91%98) — 868.5万
45. [万相之王动画开播](https://www.douyin.com/search/%E4%B8%87%E7%9B%B8%E4%B9%8B%E7%8E%8B%E5%8A%A8%E7%94%BB%E5%BC%80%E6%92%AD) — 868.2万
46. [张智霖成都开唱大湾仔老友助阵](https://www.douyin.com/search/%E5%BC%A0%E6%99%BA%E9%9C%96%E6%88%90%E9%83%BD%E5%BC%80%E5%94%B1%E5%A4%A7%E6%B9%BE%E4%BB%94%E8%80%81%E5%8F%8B%E5%8A%A9%E9%98%B5) — 865.7万
47. [麻阳县委书记廖园熙的2026](https://www.douyin.com/search/%E9%BA%BB%E9%98%B3%E5%8E%BF%E5%A7%94%E4%B9%A6%E8%AE%B0%E5%BB%96%E5%9B%AD%E7%86%99%E7%9A%842026) — 865万
48. [云南玉溪市峨山发生3.3级地震](https://www.douyin.com/search/%E4%BA%91%E5%8D%97%E7%8E%89%E6%BA%AA%E5%B8%82%E5%B3%A8%E5%B1%B1%E5%8F%91%E7%94%9F3.3%E7%BA%A7%E5%9C%B0%E9%9C%87) — 857.3万
49. [白小纯时光陀螺转出梦的开端](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%97%B6%E5%85%89%E9%99%80%E8%9E%BA%E8%BD%AC%E5%87%BA%E6%A2%A6%E7%9A%84%E5%BC%80%E7%AB%AF) — 852.7万
50. [TES官宣369离队](https://www.douyin.com/search/TES%E5%AE%98%E5%AE%A3369%E7%A6%BB%E9%98%9F) — 844.7万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-27.md)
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
