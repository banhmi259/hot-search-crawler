# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-27 08:07**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [幽门螺杆菌致癌量排名第一](https://s.weibo.com/weibo?q=%23%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%E8%87%B4%E7%99%8C%E9%87%8F%E6%8E%92%E5%90%8D%E7%AC%AC%E4%B8%80%23) — 107.3万
2. [我国近一半人感染幽门螺杆菌](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%9B%BD%E8%BF%91%E4%B8%80%E5%8D%8A%E4%BA%BA%E6%84%9F%E6%9F%93%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%23) — 77.5万
3. [多项硬核举措托稳经济](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E9%A1%B9%E7%A1%AC%E6%A0%B8%E4%B8%BE%E6%8E%AA%E6%89%98%E7%A8%B3%E7%BB%8F%E6%B5%8E%23) — 63.3万
4. [鲜牛肉43元一斤卤好只卖39块9](https://s.weibo.com/weibo?q=%23%E9%B2%9C%E7%89%9B%E8%82%8943%E5%85%83%E4%B8%80%E6%96%A4%E5%8D%A4%E5%A5%BD%E5%8F%AA%E5%8D%9639%E5%9D%979%23) — 30.1万 · 新
5. [多家银企直联账户遭AI攻击](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E5%AE%B6%E9%93%B6%E4%BC%81%E7%9B%B4%E8%81%94%E8%B4%A6%E6%88%B7%E9%81%ADAI%E6%94%BB%E5%87%BB%23) — 20.4万
6. [多纳鲁马连场超巨失误](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E7%BA%B3%E9%B2%81%E9%A9%AC%E8%BF%9E%E5%9C%BA%E8%B6%85%E5%B7%A8%E5%A4%B1%E8%AF%AF%23) — 20.3万 · 新
7. [科学家发现幽门螺杆菌天然抗体](https://s.weibo.com/weibo?q=%23%E7%A7%91%E5%AD%A6%E5%AE%B6%E5%8F%91%E7%8E%B0%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%E5%A4%A9%E7%84%B6%E6%8A%97%E4%BD%93%23) — 20.1万
8. [华晨宇肋骨摔断了](https://s.weibo.com/weibo?q=%E5%8D%8E%E6%99%A8%E5%AE%87%E8%82%8B%E9%AA%A8%E6%91%94%E6%96%AD%E4%BA%86) — 19.8万 · 热
9. [厉娜 唱功](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C+%E5%94%B1%E5%8A%9F) — 19.5万 · 演出
10. [39.9元一斤卤牛肉竟是纯猪肉](https://s.weibo.com/weibo?q=%2339.9%E5%85%83%E4%B8%80%E6%96%A4%E5%8D%A4%E7%89%9B%E8%82%89%E7%AB%9F%E6%98%AF%E7%BA%AF%E7%8C%AA%E8%82%89%23) — 19.2万
11. [凌晨到男友门外语音被拒听到女生笑](https://s.weibo.com/weibo?q=%E5%87%8C%E6%99%A8%E5%88%B0%E7%94%B7%E5%8F%8B%E9%97%A8%E5%A4%96%E8%AF%AD%E9%9F%B3%E8%A2%AB%E6%8B%92%E5%90%AC%E5%88%B0%E5%A5%B3%E7%94%9F%E7%AC%91) — 19.1万 · 新
12. [虹桥机场千余叫车仅35名司机](https://s.weibo.com/weibo?q=%23%E8%99%B9%E6%A1%A5%E6%9C%BA%E5%9C%BA%E5%8D%83%E4%BD%99%E5%8F%AB%E8%BD%A6%E4%BB%8535%E5%90%8D%E5%8F%B8%E6%9C%BA%23) — 18.7万 · 热
13. [一个综艺咋闹成这样了](https://s.weibo.com/weibo?q=%23%E4%B8%80%E4%B8%AA%E7%BB%BC%E8%89%BA%E5%92%8B%E9%97%B9%E6%88%90%E8%BF%99%E6%A0%B7%E4%BA%86%23) — 18.4万 · 热
14. [许飞深情人设争议](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E%E6%B7%B1%E6%83%85%E4%BA%BA%E8%AE%BE%E4%BA%89%E8%AE%AE) — 18.4万 · 新
15. [青稚调侃以后不缺果盘吃了](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E8%B0%83%E4%BE%83%E4%BB%A5%E5%90%8E%E4%B8%8D%E7%BC%BA%E6%9E%9C%E7%9B%98%E5%90%83%E4%BA%86%23) — 18.2万 · 热
16. [迪士尼在逃公主道歉](https://s.weibo.com/weibo?q=%23%E8%BF%AA%E5%A3%AB%E5%B0%BC%E5%9C%A8%E9%80%83%E5%85%AC%E4%B8%BB%E9%81%93%E6%AD%89%23) — 16.6万 · 热
17. [美国文化衰败速度太快](https://s.weibo.com/weibo?q=%E7%BE%8E%E5%9B%BD%E6%96%87%E5%8C%96%E8%A1%B0%E8%B4%A5%E9%80%9F%E5%BA%A6%E5%A4%AA%E5%BF%AB) — 15.1万 · 新
18. [博主质疑林更新虞书欣澄清时机](https://s.weibo.com/weibo?q=%23%E5%8D%9A%E4%B8%BB%E8%B4%A8%E7%96%91%E6%9E%97%E6%9B%B4%E6%96%B0%E8%99%9E%E4%B9%A6%E6%AC%A3%E6%BE%84%E6%B8%85%E6%97%B6%E6%9C%BA%23) — 14.1万 · 新
19. [央视曝光网红零食配料表造假](https://s.weibo.com/weibo?q=%23%E5%A4%AE%E8%A7%86%E6%9B%9D%E5%85%89%E7%BD%91%E7%BA%A2%E9%9B%B6%E9%A3%9F%E9%85%8D%E6%96%99%E8%A1%A8%E9%80%A0%E5%81%87%23) — 14万
20. [曝iPhone20Pro四曲面屏](https://s.weibo.com/weibo?q=%E6%9B%9DiPhone20Pro%E5%9B%9B%E6%9B%B2%E9%9D%A2%E5%B1%8F) — 14万
21. [曝厉娜抽烟](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%8E%89%E5%A8%9C%E6%8A%BD%E7%83%9F%23) — 13.9万 · 新
22. [总在凌晨2到4点醒可能是身体在求救](https://s.weibo.com/weibo?q=%23%E6%80%BB%E5%9C%A8%E5%87%8C%E6%99%A82%E5%88%B04%E7%82%B9%E9%86%92%E5%8F%AF%E8%83%BD%E6%98%AF%E8%BA%AB%E4%BD%93%E5%9C%A8%E6%B1%82%E6%95%91%23) — 13.8万
23. [原来我一直在无效送礼](https://s.weibo.com/weibo?q=%E5%8E%9F%E6%9D%A5%E6%88%91%E4%B8%80%E7%9B%B4%E5%9C%A8%E6%97%A0%E6%95%88%E9%80%81%E7%A4%BC) — 13.8万 · 新
24. [月薪5000一年存4万生活变廉价](https://s.weibo.com/weibo?q=%E6%9C%88%E8%96%AA5000%E4%B8%80%E5%B9%B4%E5%AD%984%E4%B8%87%E7%94%9F%E6%B4%BB%E5%8F%98%E5%BB%89%E4%BB%B7) — 13.7万 · 新
25. [王楚然热巴后第二个综艺大爆流量花](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E7%84%B6%E7%83%AD%E5%B7%B4%E5%90%8E%E7%AC%AC%E4%BA%8C%E4%B8%AA%E7%BB%BC%E8%89%BA%E5%A4%A7%E7%88%86%E6%B5%81%E9%87%8F%E8%8A%B1) — 13.7万
26. [飞雪](https://s.weibo.com/weibo?q=%E9%A3%9E%E9%9B%AA) — 13.7万 · 新
27. [欧美人不穿秋裤因为吃肉多吗](https://s.weibo.com/weibo?q=%E6%AC%A7%E7%BE%8E%E4%BA%BA%E4%B8%8D%E7%A9%BF%E7%A7%8B%E8%A3%A4%E5%9B%A0%E4%B8%BA%E5%90%83%E8%82%89%E5%A4%9A%E5%90%97) — 10.3万
28. [无痕ob纯稚](https://s.weibo.com/weibo?q=%23%E6%97%A0%E7%97%95ob%E7%BA%AF%E7%A8%9A%23) — 9.5万 · 新
29. [韩国前总统千金离婚分走47亿](https://s.weibo.com/weibo?q=%E9%9F%A9%E5%9B%BD%E5%89%8D%E6%80%BB%E7%BB%9F%E5%8D%83%E9%87%91%E7%A6%BB%E5%A9%9A%E5%88%86%E8%B5%B047%E4%BA%BF) — 9.5万
30. [王楚钦vs向鹏](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E9%92%A6vs%E5%90%91%E9%B9%8F) — 9.4万
31. [元旦临近各地消费市场暖意浓](https://s.weibo.com/weibo?q=%23%E5%85%83%E6%97%A6%E4%B8%B4%E8%BF%91%E5%90%84%E5%9C%B0%E6%B6%88%E8%B4%B9%E5%B8%82%E5%9C%BA%E6%9A%96%E6%84%8F%E6%B5%93%23) — 9.2万
32. [迈腾雅阁凯美瑞跌破13万](https://s.weibo.com/weibo?q=%E8%BF%88%E8%85%BE%E9%9B%85%E9%98%81%E5%87%AF%E7%BE%8E%E7%91%9E%E8%B7%8C%E7%A0%B413%E4%B8%87) — 9.2万
33. [王楚然被cue午餐肉小姐](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E8%A2%ABcue%E5%8D%88%E9%A4%90%E8%82%89%E5%B0%8F%E5%A7%90%23) — 9万 · 新
34. [金正恩看女儿金主爱滑雪笑容满面](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%AD%A3%E6%81%A9%E7%9C%8B%E5%A5%B3%E5%84%BF%E9%87%91%E4%B8%BB%E7%88%B1%E6%BB%91%E9%9B%AA%E7%AC%91%E5%AE%B9%E6%BB%A1%E9%9D%A2%23) — 9万 · 新
35. [岳云鹏问马思纯这脾气怎么有对象](https://s.weibo.com/weibo?q=%23%E5%B2%B3%E4%BA%91%E9%B9%8F%E9%97%AE%E9%A9%AC%E6%80%9D%E7%BA%AF%E8%BF%99%E8%84%BE%E6%B0%94%E6%80%8E%E4%B9%88%E6%9C%89%E5%AF%B9%E8%B1%A1%23) — 8万 · 新
36. [华晨宇1岁至36岁荧幕变化](https://s.weibo.com/weibo?q=%23%E5%8D%8E%E6%99%A8%E5%AE%871%E5%B2%81%E8%87%B336%E5%B2%81%E8%8D%A7%E5%B9%95%E5%8F%98%E5%8C%96%23) — 8万 · 新
37. [古巴](https://s.weibo.com/weibo?q=%E5%8F%A4%E5%B7%B4) — 7.8万
38. [黄晓明 闹太套去你的](https://s.weibo.com/weibo?q=%E9%BB%84%E6%99%93%E6%98%8E+%E9%97%B9%E5%A4%AA%E5%A5%97%E5%8E%BB%E4%BD%A0%E7%9A%84) — 7.3万 · 综艺
39. [毛晓彤好强的少女感](https://s.weibo.com/weibo?q=%23%E6%AF%9B%E6%99%93%E5%BD%A4%E5%A5%BD%E5%BC%BA%E7%9A%84%E5%B0%91%E5%A5%B3%E6%84%9F%23) — 6.8万 · 新
40. [苏新皓没给电脑打码](https://s.weibo.com/weibo?q=%23%E8%8B%8F%E6%96%B0%E7%9A%93%E6%B2%A1%E7%BB%99%E7%94%B5%E8%84%91%E6%89%93%E7%A0%81%23) — 6.7万 · 新
41. [感染幽门螺杆菌后患胃癌比例约1%](https://s.weibo.com/weibo?q=%23%E6%84%9F%E6%9F%93%E5%B9%BD%E9%97%A8%E8%9E%BA%E6%9D%86%E8%8F%8C%E5%90%8E%E6%82%A3%E8%83%83%E7%99%8C%E6%AF%94%E4%BE%8B%E7%BA%A61%25%23) — 6.7万 · 新
42. [女子称被上海出租车司机辱骂抢手机](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E7%A7%B0%E8%A2%AB%E4%B8%8A%E6%B5%B7%E5%87%BA%E7%A7%9F%E8%BD%A6%E5%8F%B8%E6%9C%BA%E8%BE%B1%E9%AA%82%E6%8A%A2%E6%89%8B%E6%9C%BA%23) — 6.1万 · 新
43. [喝下一瓶可乐身体会发生什么变化](https://s.weibo.com/weibo?q=%23%E5%96%9D%E4%B8%8B%E4%B8%80%E7%93%B6%E5%8F%AF%E4%B9%90%E8%BA%AB%E4%BD%93%E4%BC%9A%E5%8F%91%E7%94%9F%E4%BB%80%E4%B9%88%E5%8F%98%E5%8C%96%23) — 6万
44. [偷偷称体重瘦了六斤半](https://s.weibo.com/weibo?q=%E5%81%B7%E5%81%B7%E7%A7%B0%E4%BD%93%E9%87%8D%E7%98%A6%E4%BA%86%E5%85%AD%E6%96%A4%E5%8D%8A) — 5.8万
45. [龚俊虞书欣 秉灯游](https://s.weibo.com/weibo?q=%E9%BE%9A%E4%BF%8A%E8%99%9E%E4%B9%A6%E6%AC%A3+%E7%A7%89%E7%81%AF%E6%B8%B8) — 5.6万
46. [白小纯转会挂牌](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E8%BD%AC%E4%BC%9A%E6%8C%82%E7%89%8C%23) — 5.5万
47. [刘德华演唱会嘉宾林俊杰](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%BE%B7%E5%8D%8E%E6%BC%94%E5%94%B1%E4%BC%9A%E5%98%89%E5%AE%BE%E6%9E%97%E4%BF%8A%E6%9D%B0%23) — 5.4万 · 演出
48. [850吨书切脊扫描后销毁](https://s.weibo.com/weibo?q=850%E5%90%A8%E4%B9%A6%E5%88%87%E8%84%8A%E6%89%AB%E6%8F%8F%E5%90%8E%E9%94%80%E6%AF%81) — 5.3万 · 新
49. [李雪琴给王一通写的序](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E9%9B%AA%E7%90%B4%E7%BB%99%E7%8E%8B%E4%B8%80%E9%80%9A%E5%86%99%E7%9A%84%E5%BA%8F%23) — 5.3万
50. [乌克兰征兵中心现多名白发新兵](https://s.weibo.com/weibo?q=%23%E4%B9%8C%E5%85%8B%E5%85%B0%E5%BE%81%E5%85%B5%E4%B8%AD%E5%BF%83%E7%8E%B0%E5%A4%9A%E5%90%8D%E7%99%BD%E5%8F%91%E6%96%B0%E5%85%B5%23) — 5.2万 · 新

### 抖音

1. [曼城2:1纽卡斯尔联](https://www.douyin.com/search/%E6%9B%BC%E5%9F%8E2:1%E7%BA%BD%E5%8D%A1%E6%96%AF%E5%B0%94%E8%81%94) — 1209.7万
2. [伊朗警告美国勿发动攻击](https://www.douyin.com/search/%E4%BC%8A%E6%9C%97%E8%AD%A6%E5%91%8A%E7%BE%8E%E5%9B%BD%E5%8B%BF%E5%8F%91%E5%8A%A8%E6%94%BB%E5%87%BB) — 1147.4万
3. [七部门出招给民企“撑腰”](https://www.douyin.com/search/%E4%B8%83%E9%83%A8%E9%97%A8%E5%87%BA%E6%8B%9B%E7%BB%99%E6%B0%91%E4%BC%81%E2%80%9C%E6%92%91%E8%85%B0%E2%80%9D) — 1139.2万
4. [奶呼呼零食大赏](https://www.douyin.com/search/%E5%A5%B6%E5%91%BC%E5%91%BC%E9%9B%B6%E9%A3%9F%E5%A4%A7%E8%B5%8F) — 1133.4万
5. [庆祝2026的每一个时刻](https://www.douyin.com/search/%E5%BA%86%E7%A5%9D2026%E7%9A%84%E6%AF%8F%E4%B8%80%E4%B8%AA%E6%97%B6%E5%88%BB) — 1129.4万
6. [四川泸州地震](https://www.douyin.com/search/%E5%9B%9B%E5%B7%9D%E6%B3%B8%E5%B7%9E%E5%9C%B0%E9%9C%87) — 1126.3万
7. [王楚钦2:1击败向鹏](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A62:1%E5%87%BB%E8%B4%A5%E5%90%91%E9%B9%8F) — 1075.4万
8. [浙BA宁海战胜台州](https://www.douyin.com/search/%E6%B5%99BA%E5%AE%81%E6%B5%B7%E6%88%98%E8%83%9C%E5%8F%B0%E5%B7%9E) — 1058.6万
9. [2027年公历与2021年完全重合](https://www.douyin.com/search/2027%E5%B9%B4%E5%85%AC%E5%8E%86%E4%B8%8E2021%E5%B9%B4%E5%AE%8C%E5%85%A8%E9%87%8D%E5%90%88) — 1053.9万
10. [北京首钢128:104胜广东东阳光](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E9%A6%96%E9%92%A2128:104%E8%83%9C%E5%B9%BF%E4%B8%9C%E4%B8%9C%E9%98%B3%E5%85%89) — 944.4万
11. [虎门半程马拉松开跑](https://www.douyin.com/search/%E8%99%8E%E9%97%A8%E5%8D%8A%E7%A8%8B%E9%A9%AC%E6%8B%89%E6%9D%BE%E5%BC%80%E8%B7%91) — 943.3万
12. [秋冬女生的年度风格穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%A5%B3%E7%94%9F%E7%9A%84%E5%B9%B4%E5%BA%A6%E9%A3%8E%E6%A0%BC%E7%A9%BF%E6%90%AD) — 943.3万
13. [掘金116:108战胜勇士](https://www.douyin.com/search/%E6%8E%98%E9%87%91116:108%E6%88%98%E8%83%9C%E5%8B%87%E5%A3%AB) — 936.3万
14. [小个子韩系跨年穿搭预备备](https://www.douyin.com/search/%E5%B0%8F%E4%B8%AA%E5%AD%90%E9%9F%A9%E7%B3%BB%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD%E9%A2%84%E5%A4%87%E5%A4%87) — 933.8万
15. [有关草莓的四个真相](https://www.douyin.com/search/%E6%9C%89%E5%85%B3%E8%8D%89%E8%8E%93%E7%9A%84%E5%9B%9B%E4%B8%AA%E7%9C%9F%E7%9B%B8) — 926.2万
16. [火影阳之力鸣人技能初爆料](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E9%98%B3%E4%B9%8B%E5%8A%9B%E9%B8%A3%E4%BA%BA%E6%8A%80%E8%83%BD%E5%88%9D%E7%88%86%E6%96%99) — 925.2万
17. [北京地铁22号线发车](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E5%9C%B0%E9%93%8122%E5%8F%B7%E7%BA%BF%E5%8F%91%E8%BD%A6) — 922.8万
18. [王嘉尔广州演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E5%B9%BF%E5%B7%9E%E6%BC%94%E5%94%B1%E4%BC%9A) — 914.9万
19. [开元名都酒店强制客人下载App](https://www.douyin.com/search/%E5%BC%80%E5%85%83%E5%90%8D%E9%83%BD%E9%85%92%E5%BA%97%E5%BC%BA%E5%88%B6%E5%AE%A2%E4%BA%BA%E4%B8%8B%E8%BD%BDApp) — 911.4万
20. [我问风我老没老 它说这样就挺好](https://www.douyin.com/search/%E6%88%91%E9%97%AE%E9%A3%8E%E6%88%91%E8%80%81%E6%B2%A1%E8%80%81%20%E5%AE%83%E8%AF%B4%E8%BF%99%E6%A0%B7%E5%B0%B1%E6%8C%BA%E5%A5%BD) — 909.4万
21. [24岁电竞选手Moyan突发脑出血](https://www.douyin.com/search/24%E5%B2%81%E7%94%B5%E7%AB%9E%E9%80%89%E6%89%8BMoyan%E7%AA%81%E5%8F%91%E8%84%91%E5%87%BA%E8%A1%80) — 907.8万
22. [NBA首次上演詹姆斯父子对决](https://www.douyin.com/search/NBA%E9%A6%96%E6%AC%A1%E4%B8%8A%E6%BC%94%E8%A9%B9%E5%A7%86%E6%96%AF%E7%88%B6%E5%AD%90%E5%AF%B9%E5%86%B3) — 905.7万
23. [喊赵春旭吃烙饼煎饼摊主回应](https://www.douyin.com/search/%E5%96%8A%E8%B5%B5%E6%98%A5%E6%97%AD%E5%90%83%E7%83%99%E9%A5%BC%E7%85%8E%E9%A5%BC%E6%91%8A%E4%B8%BB%E5%9B%9E%E5%BA%94) — 900.1万
24. [王楚钦梁靖崑2:1胜温瑞博向鹏](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A6%E6%A2%81%E9%9D%96%E5%B4%912:1%E8%83%9C%E6%B8%A9%E7%91%9E%E5%8D%9A%E5%90%91%E9%B9%8F) — 870.3万
25. [俄罗斯坠崖逃生博主感谢救命村民](https://www.douyin.com/search/%E4%BF%84%E7%BD%97%E6%96%AF%E5%9D%A0%E5%B4%96%E9%80%83%E7%94%9F%E5%8D%9A%E4%B8%BB%E6%84%9F%E8%B0%A2%E6%95%91%E5%91%BD%E6%9D%91%E6%B0%91) — 869万
26. [北极圈断暖断水普京质问俄官员](https://www.douyin.com/search/%E5%8C%97%E6%9E%81%E5%9C%88%E6%96%AD%E6%9A%96%E6%96%AD%E6%B0%B4%E6%99%AE%E4%BA%AC%E8%B4%A8%E9%97%AE%E4%BF%84%E5%AE%98%E5%91%98) — 868.5万
27. [张智霖成都开唱大湾仔老友助阵](https://www.douyin.com/search/%E5%BC%A0%E6%99%BA%E9%9C%96%E6%88%90%E9%83%BD%E5%BC%80%E5%94%B1%E5%A4%A7%E6%B9%BE%E4%BB%94%E8%80%81%E5%8F%8B%E5%8A%A9%E9%98%B5) — 865.7万
28. [麻阳县委书记廖园熙的2026](https://www.douyin.com/search/%E9%BA%BB%E9%98%B3%E5%8E%BF%E5%A7%94%E4%B9%A6%E8%AE%B0%E5%BB%96%E5%9B%AD%E7%86%99%E7%9A%842026) — 865万
29. [TES官宣369离队](https://www.douyin.com/search/TES%E5%AE%98%E5%AE%A3369%E7%A6%BB%E9%98%9F) — 844.7万
30. [薛之谦周深台上互抢麦克风](https://www.douyin.com/search/%E8%96%9B%E4%B9%8B%E8%B0%A6%E5%91%A8%E6%B7%B1%E5%8F%B0%E4%B8%8A%E4%BA%92%E6%8A%A2%E9%BA%A6%E5%85%8B%E9%A3%8E) — 807.7万
31. [普京签署总统令征兵28.6万人](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E7%AD%BE%E7%BD%B2%E6%80%BB%E7%BB%9F%E4%BB%A4%E5%BE%81%E5%85%B528.6%E4%B8%87%E4%BA%BA) — 804.4万
32. [大主宰3炎帝一家同框](https://www.douyin.com/search/%E5%A4%A7%E4%B8%BB%E5%AE%B03%E7%82%8E%E5%B8%9D%E4%B8%80%E5%AE%B6%E5%90%8C%E6%A1%86) — 804.3万
33. [袁一琦重庆演唱会](https://www.douyin.com/search/%E8%A2%81%E4%B8%80%E7%90%A6%E9%87%8D%E5%BA%86%E6%BC%94%E5%94%B1%E4%BC%9A) — 804.1万
34. [跟着Tim沉浸式脆皮捏捏](https://www.douyin.com/search/%E8%B7%9F%E7%9D%80Tim%E6%B2%89%E6%B5%B8%E5%BC%8F%E8%84%86%E7%9A%AE%E6%8D%8F%E6%8D%8F) — 797.5万
35. [许飞厉娜没和好](https://www.douyin.com/search/%E8%AE%B8%E9%A3%9E%E5%8E%89%E5%A8%9C%E6%B2%A1%E5%92%8C%E5%A5%BD) — 786.8万
36. [所以万物都伤悲](https://www.douyin.com/search/%E6%89%80%E4%BB%A5%E4%B8%87%E7%89%A9%E9%83%BD%E4%BC%A4%E6%82%B2) — 785.6万
37. [渝超江津战胜两江](https://www.douyin.com/search/%E6%B8%9D%E8%B6%85%E6%B1%9F%E6%B4%A5%E6%88%98%E8%83%9C%E4%B8%A4%E6%B1%9F) — 782.1万
38. [查看你的抖音2026年度回忆](https://www.douyin.com/search/%E6%9F%A5%E7%9C%8B%E4%BD%A0%E7%9A%84%E6%8A%96%E9%9F%B32026%E5%B9%B4%E5%BA%A6%E5%9B%9E%E5%BF%86) — 781.5万
39. [华晨宇自曝摔断一根肋骨仍登台](https://www.douyin.com/search/%E5%8D%8E%E6%99%A8%E5%AE%87%E8%87%AA%E6%9B%9D%E6%91%94%E6%96%AD%E4%B8%80%E6%A0%B9%E8%82%8B%E9%AA%A8%E4%BB%8D%E7%99%BB%E5%8F%B0) — 777.4万
40. [向野三火轮番破冰李宇春](https://www.douyin.com/search/%E5%90%91%E9%87%8E%E4%B8%89%E7%81%AB%E8%BD%AE%E7%95%AA%E7%A0%B4%E5%86%B0%E6%9D%8E%E5%AE%87%E6%98%A5) — 777万
41. [迪温琴佐复出](https://www.douyin.com/search/%E8%BF%AA%E6%B8%A9%E7%90%B4%E4%BD%90%E5%A4%8D%E5%87%BA) — 775万
42. [紫色大丽花母子对峙好抓马](https://www.douyin.com/search/%E7%B4%AB%E8%89%B2%E5%A4%A7%E4%B8%BD%E8%8A%B1%E6%AF%8D%E5%AD%90%E5%AF%B9%E5%B3%99%E5%A5%BD%E6%8A%93%E9%A9%AC) — 773.8万
43. [保洁大叔上海街头拍硬帅大片](https://www.douyin.com/search/%E4%BF%9D%E6%B4%81%E5%A4%A7%E5%8F%94%E4%B8%8A%E6%B5%B7%E8%A1%97%E5%A4%B4%E6%8B%8D%E7%A1%AC%E5%B8%85%E5%A4%A7%E7%89%87) — 773.2万
44. [一诺戈娅FMVP皮肤即将上线](https://www.douyin.com/search/%E4%B8%80%E8%AF%BA%E6%88%88%E5%A8%85FMVP%E7%9A%AE%E8%82%A4%E5%8D%B3%E5%B0%86%E4%B8%8A%E7%BA%BF) — 773.1万
45. [我想 保护你不再受伤](https://www.douyin.com/search/%E6%88%91%E6%83%B3%20%E4%BF%9D%E6%8A%A4%E4%BD%A0%E4%B8%8D%E5%86%8D%E5%8F%97%E4%BC%A4) — 772.8万
46. [詹姆斯回应园区冠军质疑](https://www.douyin.com/search/%E8%A9%B9%E5%A7%86%E6%96%AF%E5%9B%9E%E5%BA%94%E5%9B%AD%E5%8C%BA%E5%86%A0%E5%86%9B%E8%B4%A8%E7%96%91) — 772.6万
47. [神探狄仁杰女角色仿妆合集](https://www.douyin.com/search/%E7%A5%9E%E6%8E%A2%E7%8B%84%E4%BB%81%E6%9D%B0%E5%A5%B3%E8%A7%92%E8%89%B2%E4%BB%BF%E5%A6%86%E5%90%88%E9%9B%86) — 772.4万
48. [你失约的威海我替你去了](https://www.douyin.com/search/%E4%BD%A0%E5%A4%B1%E7%BA%A6%E7%9A%84%E5%A8%81%E6%B5%B7%E6%88%91%E6%9B%BF%E4%BD%A0%E5%8E%BB%E4%BA%86) — 772万
49. [韩系御姐穿搭感觉至上](https://www.douyin.com/search/%E9%9F%A9%E7%B3%BB%E5%BE%A1%E5%A7%90%E7%A9%BF%E6%90%AD%E6%84%9F%E8%A7%89%E8%87%B3%E4%B8%8A) — 771.7万
50. [村驴白菜酥锅交作业了](https://www.douyin.com/search/%E6%9D%91%E9%A9%B4%E7%99%BD%E8%8F%9C%E9%85%A5%E9%94%85%E4%BA%A4%E4%BD%9C%E4%B8%9A%E4%BA%86) — 771.1万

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
