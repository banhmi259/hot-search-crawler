# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-28 11:21**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [男子为讨吉利在新房放烟花女儿气炸](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E4%B8%BA%E8%AE%A8%E5%90%89%E5%88%A9%E5%9C%A8%E6%96%B0%E6%88%BF%E6%94%BE%E7%83%9F%E8%8A%B1%E5%A5%B3%E5%84%BF%E6%B0%94%E7%82%B8%23) — 155万 · 热
2. [陕西34岁高中教师坠亡](https://s.weibo.com/weibo?q=%23%E9%99%95%E8%A5%BF34%E5%B2%81%E9%AB%98%E4%B8%AD%E6%95%99%E5%B8%88%E5%9D%A0%E4%BA%A1%23) — 91.4万 · 新
3. [16岁女生持刀伤人被抓](https://s.weibo.com/weibo?q=%2316%E5%B2%81%E5%A5%B3%E7%94%9F%E6%8C%81%E5%88%80%E4%BC%A4%E4%BA%BA%E8%A2%AB%E6%8A%93%23) — 74.9万 · 热
4. [冬季户外运动释放文旅消费新活力](https://s.weibo.com/weibo?q=%23%E5%86%AC%E5%AD%A3%E6%88%B7%E5%A4%96%E8%BF%90%E5%8A%A8%E9%87%8A%E6%94%BE%E6%96%87%E6%97%85%E6%B6%88%E8%B4%B9%E6%96%B0%E6%B4%BB%E5%8A%9B%23) — 74.3万 · 新
5. [梁靖崑趴下给王楚钦让位](https://s.weibo.com/weibo?q=%23%E6%A2%81%E9%9D%96%E5%B4%91%E8%B6%B4%E4%B8%8B%E7%BB%99%E7%8E%8B%E6%A5%9A%E9%92%A6%E8%AE%A9%E4%BD%8D%23) — 52.6万
6. [千万别穿珊瑚绒睡衣做饭了](https://s.weibo.com/weibo?q=%23%E5%8D%83%E4%B8%87%E5%88%AB%E7%A9%BF%E7%8F%8A%E7%91%9A%E7%BB%92%E7%9D%A1%E8%A1%A3%E5%81%9A%E9%A5%AD%E4%BA%86%23) — 49.4万 · 新
7. [海南省省长要求查清谁在通风报信](https://s.weibo.com/weibo?q=%23%E6%B5%B7%E5%8D%97%E7%9C%81%E7%9C%81%E9%95%BF%E8%A6%81%E6%B1%82%E6%9F%A5%E6%B8%85%E8%B0%81%E5%9C%A8%E9%80%9A%E9%A3%8E%E6%8A%A5%E4%BF%A1%23) — 45.9万 · 热
8. [我国多领域突破纪录](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%9B%BD%E5%A4%9A%E9%A2%86%E5%9F%9F%E7%AA%81%E7%A0%B4%E7%BA%AA%E5%BD%95%23) — 41.4万
9. [特朗普拒签芯片管制法案](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E6%8B%92%E7%AD%BE%E8%8A%AF%E7%89%87%E7%AE%A1%E5%88%B6%E6%B3%95%E6%A1%88%23) — 28.3万
10. [我一会会会会会计的小李](https://s.weibo.com/weibo?q=%E6%88%91%E4%B8%80%E4%BC%9A%E4%BC%9A%E4%BC%9A%E4%BC%9A%E4%BC%9A%E8%AE%A1%E7%9A%84%E5%B0%8F%E6%9D%8E) — 27.1万
11. [金枝欲孽掌心雪](https://s.weibo.com/weibo?q=%E9%87%91%E6%9E%9D%E6%AC%B2%E5%AD%BD%E6%8E%8C%E5%BF%83%E9%9B%AA) — 27.1万 · 新
12. [天津一幼儿园老师涉嫌针扎幼儿被刑拘](https://s.weibo.com/weibo?q=%23%E5%A4%A9%E6%B4%A5%E4%B8%80%E5%B9%BC%E5%84%BF%E5%9B%AD%E8%80%81%E5%B8%88%E6%B6%89%E5%AB%8C%E9%92%88%E6%89%8E%E5%B9%BC%E5%84%BF%E8%A2%AB%E5%88%91%E6%8B%98%23) — 27.1万 · 新
13. [李宇春倪妮认识十几年](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E5%AE%87%E6%98%A5%E5%80%AA%E5%A6%AE%E8%AE%A4%E8%AF%86%E5%8D%81%E5%87%A0%E5%B9%B4%23) — 27.1万 · 综艺
14. [许飞 退群](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E+%E9%80%80%E7%BE%A4) — 27.1万 · 热
15. [演员杨采钰和丈夫张弘正](https://s.weibo.com/weibo?q=%23%E6%BC%94%E5%91%98%E6%9D%A8%E9%87%87%E9%92%B0%E5%92%8C%E4%B8%88%E5%A4%AB%E5%BC%A0%E5%BC%98%E6%AD%A3%23) — 27.1万 · 热
16. [刘浩存新剧被指美化未成年嫁傻子](https://s.weibo.com/weibo?q=%E5%88%98%E6%B5%A9%E5%AD%98%E6%96%B0%E5%89%A7%E8%A2%AB%E6%8C%87%E7%BE%8E%E5%8C%96%E6%9C%AA%E6%88%90%E5%B9%B4%E5%AB%81%E5%82%BB%E5%AD%90) — 27.1万 · 热
17. [网传上海陆家嘴外卖被管制](https://s.weibo.com/weibo?q=%E7%BD%91%E4%BC%A0%E4%B8%8A%E6%B5%B7%E9%99%86%E5%AE%B6%E5%98%B4%E5%A4%96%E5%8D%96%E8%A2%AB%E7%AE%A1%E5%88%B6) — 27.1万 · 新
18. [时代峰峻发严正声明](https://s.weibo.com/weibo?q=%E6%97%B6%E4%BB%A3%E5%B3%B0%E5%B3%BB%E5%8F%91%E4%B8%A5%E6%AD%A3%E5%A3%B0%E6%98%8E) — 27.1万 · 新
19. [华山负债80亿门票钱不归自己](https://s.weibo.com/weibo?q=%E5%8D%8E%E5%B1%B1%E8%B4%9F%E5%80%BA80%E4%BA%BF%E9%97%A8%E7%A5%A8%E9%92%B1%E4%B8%8D%E5%BD%92%E8%87%AA%E5%B7%B1) — 27.1万 · 新
20. [上海女子拒强生道歉要法律严惩](https://s.weibo.com/weibo?q=%E4%B8%8A%E6%B5%B7%E5%A5%B3%E5%AD%90%E6%8B%92%E5%BC%BA%E7%94%9F%E9%81%93%E6%AD%89%E8%A6%81%E6%B3%95%E5%BE%8B%E4%B8%A5%E6%83%A9) — 27.1万 · 新
21. [东风日产NX7把冬季出行变舒适区](https://s.weibo.com/weibo?q=%23%E4%B8%9C%E9%A3%8E%E6%97%A5%E4%BA%A7NX7%E6%8A%8A%E5%86%AC%E5%AD%A3%E5%87%BA%E8%A1%8C%E5%8F%98%E8%88%92%E9%80%82%E5%8C%BA%23) — 27.1万 · 新
22. [文王](https://s.weibo.com/weibo?q=%E6%96%87%E7%8E%8B) — 27.1万
23. [大厂裁员说成释放去外部生态](https://s.weibo.com/weibo?q=%E5%A4%A7%E5%8E%82%E8%A3%81%E5%91%98%E8%AF%B4%E6%88%90%E9%87%8A%E6%94%BE%E5%8E%BB%E5%A4%96%E9%83%A8%E7%94%9F%E6%80%81) — 27.1万
24. [迪丽热巴ELLE开年刊](https://s.weibo.com/weibo?q=%E8%BF%AA%E4%B8%BD%E7%83%AD%E5%B7%B4ELLE%E5%BC%80%E5%B9%B4%E5%88%8A) — 27.1万 · 新
25. [明星代言时间最长的品牌](https://s.weibo.com/weibo?q=%23%E6%98%8E%E6%98%9F%E4%BB%A3%E8%A8%80%E6%97%B6%E9%97%B4%E6%9C%80%E9%95%BF%E7%9A%84%E5%93%81%E7%89%8C%23) — 27.1万 · 新
26. [青青草原往王者峡谷的来信](https://s.weibo.com/weibo?q=%23%E9%9D%92%E9%9D%92%E8%8D%89%E5%8E%9F%E5%BE%80%E7%8E%8B%E8%80%85%E5%B3%A1%E8%B0%B7%E7%9A%84%E6%9D%A5%E4%BF%A1%23) — 27.1万 · 新
27. [在北京上班一年从全妆到洗脸](https://s.weibo.com/weibo?q=%E5%9C%A8%E5%8C%97%E4%BA%AC%E4%B8%8A%E7%8F%AD%E4%B8%80%E5%B9%B4%E4%BB%8E%E5%85%A8%E5%A6%86%E5%88%B0%E6%B4%97%E8%84%B8) — 26.6万
28. [杨瀚森上场](https://s.weibo.com/weibo?q=%23%E6%9D%A8%E7%80%9A%E6%A3%AE%E4%B8%8A%E5%9C%BA%23) — 26.5万 · 新
29. [纯稚 发卖](https://s.weibo.com/weibo?q=%E7%BA%AF%E7%A8%9A+%E5%8F%91%E5%8D%96) — 26.5万 · 热
30. [曝内娱大部分明星都接不到剧本](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%86%85%E5%A8%B1%E5%A4%A7%E9%83%A8%E5%88%86%E6%98%8E%E6%98%9F%E9%83%BD%E6%8E%A5%E4%B8%8D%E5%88%B0%E5%89%A7%E6%9C%AC%23) — 26.4万 · 热
31. [老员工为什么不愿带新人了](https://s.weibo.com/weibo?q=%E8%80%81%E5%91%98%E5%B7%A5%E4%B8%BA%E4%BB%80%E4%B9%88%E4%B8%8D%E6%84%BF%E5%B8%A6%E6%96%B0%E4%BA%BA%E4%BA%86) — 25.4万
32. [我是磊儿我也反对我是贾静雯我也谈](https://s.weibo.com/weibo?q=%23%E6%88%91%E6%98%AF%E7%A3%8A%E5%84%BF%E6%88%91%E4%B9%9F%E5%8F%8D%E5%AF%B9%E6%88%91%E6%98%AF%E8%B4%BE%E9%9D%99%E9%9B%AF%E6%88%91%E4%B9%9F%E8%B0%88%23) — 24万 · 剧集
33. [林俊杰还没站稳升降台就下降](https://s.weibo.com/weibo?q=%23%E6%9E%97%E4%BF%8A%E6%9D%B0%E8%BF%98%E6%B2%A1%E7%AB%99%E7%A8%B3%E5%8D%87%E9%99%8D%E5%8F%B0%E5%B0%B1%E4%B8%8B%E9%99%8D%23) — 23.7万 · 新
34. [青稚 破圈](https://s.weibo.com/weibo?q=%E9%9D%92%E7%A8%9A+%E7%A0%B4%E5%9C%88) — 23.7万 · 新
35. [王者喜羊羊联动原班人马](https://s.weibo.com/weibo?q=%E7%8E%8B%E8%80%85%E5%96%9C%E7%BE%8A%E7%BE%8A%E8%81%94%E5%8A%A8%E5%8E%9F%E7%8F%AD%E4%BA%BA%E9%A9%AC) — 23.6万 · 新
36. [蒙古国白灾黄羊跳围栏涌入内蒙](https://s.weibo.com/weibo?q=%E8%92%99%E5%8F%A4%E5%9B%BD%E7%99%BD%E7%81%BE%E9%BB%84%E7%BE%8A%E8%B7%B3%E5%9B%B4%E6%A0%8F%E6%B6%8C%E5%85%A5%E5%86%85%E8%92%99) — 21.6万 · 热
37. [上海虹桥站打车超1200人排队](https://s.weibo.com/weibo?q=%E4%B8%8A%E6%B5%B7%E8%99%B9%E6%A1%A5%E7%AB%99%E6%89%93%E8%BD%A6%E8%B6%851200%E4%BA%BA%E6%8E%92%E9%98%9F) — 20.9万
38. [三文鱼 产地人从不生吃](https://s.weibo.com/weibo?q=%E4%B8%89%E6%96%87%E9%B1%BC+%E4%BA%A7%E5%9C%B0%E4%BA%BA%E4%BB%8E%E4%B8%8D%E7%94%9F%E5%90%83) — 20.3万
39. [青稚竟然被赵冬苓夸了](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E7%AB%9F%E7%84%B6%E8%A2%AB%E8%B5%B5%E5%86%AC%E8%8B%93%E5%A4%B8%E4%BA%86%23) — 20.1万
40. [吴宜泽 孙怡](https://s.weibo.com/weibo?q=%E5%90%B4%E5%AE%9C%E6%B3%BD+%E5%AD%99%E6%80%A1) — 19.8万 · 新
41. [特朗普再次强调台湾属于中国](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E5%86%8D%E6%AC%A1%E5%BC%BA%E8%B0%83%E5%8F%B0%E6%B9%BE%E5%B1%9E%E4%BA%8E%E4%B8%AD%E5%9B%BD%23) — 19.1万 · 新
42. [美顺与长生婚姻到最后拼的是良心](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%A9%9A%E5%A7%BB%E5%88%B0%E6%9C%80%E5%90%8E%E6%8B%BC%E7%9A%84%E6%98%AF%E8%89%AF%E5%BF%83%23) — 18.9万 · 新
43. [A股胜率攀高](https://s.weibo.com/weibo?q=%23A%E8%82%A1%E8%83%9C%E7%8E%87%E6%94%80%E9%AB%98%23) — 18.8万 · 新
44. [陈冲演疯批过气女明星](https://s.weibo.com/weibo?q=%23%E9%99%88%E5%86%B2%E6%BC%94%E7%96%AF%E6%89%B9%E8%BF%87%E6%B0%94%E5%A5%B3%E6%98%8E%E6%98%9F%23) — 18.8万 · 新
45. [王者荣耀](https://s.weibo.com/weibo?q=%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80) — 18.8万 · 新
46. [古巴](https://s.weibo.com/weibo?q=%E5%8F%A4%E5%B7%B4) — 17.9万
47. [长大后才懂老师看我们的眼神](https://s.weibo.com/weibo?q=%23%E9%95%BF%E5%A4%A7%E5%90%8E%E6%89%8D%E6%87%82%E8%80%81%E5%B8%88%E7%9C%8B%E6%88%91%E4%BB%AC%E7%9A%84%E7%9C%BC%E7%A5%9E%23) — 16.6万
48. [宁静54岁没有法令纹的保养方法](https://s.weibo.com/weibo?q=%23%E5%AE%81%E9%9D%9954%E5%B2%81%E6%B2%A1%E6%9C%89%E6%B3%95%E4%BB%A4%E7%BA%B9%E7%9A%84%E4%BF%9D%E5%85%BB%E6%96%B9%E6%B3%95%23) — 15.7万
49. [檀健次六色应援棒买齐1668](https://s.weibo.com/weibo?q=%E6%AA%80%E5%81%A5%E6%AC%A1%E5%85%AD%E8%89%B2%E5%BA%94%E6%8F%B4%E6%A3%92%E4%B9%B0%E9%BD%901668) — 15万 · 新
50. [蒙古国回应白灾](https://s.weibo.com/weibo?q=%23%E8%92%99%E5%8F%A4%E5%9B%BD%E5%9B%9E%E5%BA%94%E7%99%BD%E7%81%BE%23) — 14万

### 抖音

1. [特朗普称不会签署芯片管制法案](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E7%A7%B0%E4%B8%8D%E4%BC%9A%E7%AD%BE%E7%BD%B2%E8%8A%AF%E7%89%87%E7%AE%A1%E5%88%B6%E6%B3%95%E6%A1%88) — 1195.9万
2. [俄乌停火结束恢复互袭](https://www.douyin.com/search/%E4%BF%84%E4%B9%8C%E5%81%9C%E7%81%AB%E7%BB%93%E6%9D%9F%E6%81%A2%E5%A4%8D%E4%BA%92%E8%A2%AD) — 1163.9万
3. [古巴称已做好应对侵略准备](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E7%A7%B0%E5%B7%B2%E5%81%9A%E5%A5%BD%E5%BA%94%E5%AF%B9%E4%BE%B5%E7%95%A5%E5%87%86%E5%A4%87) — 1163.2万
4. [山东魏桥2026乒超男团夺冠](https://www.douyin.com/search/%E5%B1%B1%E4%B8%9C%E9%AD%8F%E6%A1%A52026%E4%B9%92%E8%B6%85%E7%94%B7%E5%9B%A2%E5%A4%BA%E5%86%A0) — 1144.6万
5. [我国AI词元调用量半年再翻倍](https://www.douyin.com/search/%E6%88%91%E5%9B%BDAI%E8%AF%8D%E5%85%83%E8%B0%83%E7%94%A8%E9%87%8F%E5%8D%8A%E5%B9%B4%E5%86%8D%E7%BF%BB%E5%80%8D) — 1139.1万
6. [三个关键字看中国之“进”](https://www.douyin.com/search/%E4%B8%89%E4%B8%AA%E5%85%B3%E9%94%AE%E5%AD%97%E7%9C%8B%E4%B8%AD%E5%9B%BD%E4%B9%8B%E2%80%9C%E8%BF%9B%E2%80%9D) — 1139万
7. [交换一个被真心打动的时刻](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E4%B8%80%E4%B8%AA%E8%A2%AB%E7%9C%9F%E5%BF%83%E6%89%93%E5%8A%A8%E7%9A%84%E6%97%B6%E5%88%BB) — 1120.5万
8. [江西省委原常委任珠峰被查](https://www.douyin.com/search/%E6%B1%9F%E8%A5%BF%E7%9C%81%E5%A7%94%E5%8E%9F%E5%B8%B8%E5%A7%94%E4%BB%BB%E7%8F%A0%E5%B3%B0%E8%A2%AB%E6%9F%A5) — 1081万
9. [和平精英刺激杯决赛](https://www.douyin.com/search/%E5%92%8C%E5%B9%B3%E7%B2%BE%E8%8B%B1%E5%88%BA%E6%BF%80%E6%9D%AF%E5%86%B3%E8%B5%9B) — 1077.7万
10. [拉什福德破门助曼联全取三分](https://www.douyin.com/search/%E6%8B%89%E4%BB%80%E7%A6%8F%E5%BE%B7%E7%A0%B4%E9%97%A8%E5%8A%A9%E6%9B%BC%E8%81%94%E5%85%A8%E5%8F%96%E4%B8%89%E5%88%86) — 1054.6万
11. [梁靖崑庆祝乒超三连冠](https://www.douyin.com/search/%E6%A2%81%E9%9D%96%E5%B4%91%E5%BA%86%E7%A5%9D%E4%B9%92%E8%B6%85%E4%B8%89%E8%BF%9E%E5%86%A0) — 1052.8万
12. [火影阳之力鸣人图标CG首曝](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E9%98%B3%E4%B9%8B%E5%8A%9B%E9%B8%A3%E4%BA%BA%E5%9B%BE%E6%A0%87CG%E9%A6%96%E6%9B%9D) — 946.7万
13. [詹姆斯父子签名球星卡全球仅1张](https://www.douyin.com/search/%E8%A9%B9%E5%A7%86%E6%96%AF%E7%88%B6%E5%AD%90%E7%AD%BE%E5%90%8D%E7%90%83%E6%98%9F%E5%8D%A1%E5%85%A8%E7%90%83%E4%BB%851%E5%BC%A0) — 943.2万
14. [弗拉格41分率独行侠逆转太阳](https://www.douyin.com/search/%E5%BC%97%E6%8B%89%E6%A0%BC41%E5%88%86%E7%8E%87%E7%8B%AC%E8%A1%8C%E4%BE%A0%E9%80%86%E8%BD%AC%E5%A4%AA%E9%98%B3) — 937.6万
15. [古巴各界反对美国对古军事威胁](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E5%90%84%E7%95%8C%E5%8F%8D%E5%AF%B9%E7%BE%8E%E5%9B%BD%E5%AF%B9%E5%8F%A4%E5%86%9B%E4%BA%8B%E5%A8%81%E8%83%81) — 937万
16. [青稚获刺激杯FMVP](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E8%8E%B7%E5%88%BA%E6%BF%80%E6%9D%AFFMVP) — 936.8万
17. [开拓者队记质疑杨瀚森出场安排](https://www.douyin.com/search/%E5%BC%80%E6%8B%93%E8%80%85%E9%98%9F%E8%AE%B0%E8%B4%A8%E7%96%91%E6%9D%A8%E7%80%9A%E6%A3%AE%E5%87%BA%E5%9C%BA%E5%AE%89%E6%8E%92) — 935.6万
18. [陈幸同乒超夺冠年度收官](https://www.douyin.com/search/%E9%99%88%E5%B9%B8%E5%90%8C%E4%B9%92%E8%B6%85%E5%A4%BA%E5%86%A0%E5%B9%B4%E5%BA%A6%E6%94%B6%E5%AE%98) — 930.9万
19. [捷龙三号海上发射任务圆满成功](https://www.douyin.com/search/%E6%8D%B7%E9%BE%99%E4%B8%89%E5%8F%B7%E6%B5%B7%E4%B8%8A%E5%8F%91%E5%B0%84%E4%BB%BB%E5%8A%A1%E5%9C%86%E6%BB%A1%E6%88%90%E5%8A%9F) — 928.9万
20. [“西安城墙没有老砖”不实](https://www.douyin.com/search/%E2%80%9C%E8%A5%BF%E5%AE%89%E5%9F%8E%E5%A2%99%E6%B2%A1%E6%9C%89%E8%80%81%E7%A0%96%E2%80%9D%E4%B8%8D%E5%AE%9E) — 924.1万
21. [你不必衣锦也可以还乡](https://www.douyin.com/search/%E4%BD%A0%E4%B8%8D%E5%BF%85%E8%A1%A3%E9%94%A6%E4%B9%9F%E5%8F%AF%E4%BB%A5%E8%BF%98%E4%B9%A1) — 920.5万
22. [周昊获福马女子组中国籍冠军](https://www.douyin.com/search/%E5%91%A8%E6%98%8A%E8%8E%B7%E7%A6%8F%E9%A9%AC%E5%A5%B3%E5%AD%90%E7%BB%84%E4%B8%AD%E5%9B%BD%E7%B1%8D%E5%86%A0%E5%86%9B) — 912.1万
23. [青稚总决赛首日伤害贡献双第一](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E6%80%BB%E5%86%B3%E8%B5%9B%E9%A6%96%E6%97%A5%E4%BC%A4%E5%AE%B3%E8%B4%A1%E7%8C%AE%E5%8F%8C%E7%AC%AC%E4%B8%80) — 897.8万
24. [黄晓明发起翻唱闹太套挑战](https://www.douyin.com/search/%E9%BB%84%E6%99%93%E6%98%8E%E5%8F%91%E8%B5%B7%E7%BF%BB%E5%94%B1%E9%97%B9%E5%A4%AA%E5%A5%97%E6%8C%91%E6%88%98) — 896.9万
25. [美前防长谈对古巴动武风险](https://www.douyin.com/search/%E7%BE%8E%E5%89%8D%E9%98%B2%E9%95%BF%E8%B0%88%E5%AF%B9%E5%8F%A4%E5%B7%B4%E5%8A%A8%E6%AD%A6%E9%A3%8E%E9%99%A9) — 896万
26. [戈娅首款传说皮肤千光之诺曝光](https://www.douyin.com/search/%E6%88%88%E5%A8%85%E9%A6%96%E6%AC%BE%E4%BC%A0%E8%AF%B4%E7%9A%AE%E8%82%A4%E5%8D%83%E5%85%89%E4%B9%8B%E8%AF%BA%E6%9B%9D%E5%85%89) — 894.7万
27. [上学丑关我放学什么事](https://www.douyin.com/search/%E4%B8%8A%E5%AD%A6%E4%B8%91%E5%85%B3%E6%88%91%E6%94%BE%E5%AD%A6%E4%BB%80%E4%B9%88%E4%BA%8B) — 874.6万
28. [又被武家坡硬控了](https://www.douyin.com/search/%E5%8F%88%E8%A2%AB%E6%AD%A6%E5%AE%B6%E5%9D%A1%E7%A1%AC%E6%8E%A7%E4%BA%86) — 864万
29. [九键盲打挑战](https://www.douyin.com/search/%E4%B9%9D%E9%94%AE%E7%9B%B2%E6%89%93%E6%8C%91%E6%88%98) — 861.8万
30. [2027第一签怎么这么懂我](https://www.douyin.com/search/2027%E7%AC%AC%E4%B8%80%E7%AD%BE%E6%80%8E%E4%B9%88%E8%BF%99%E4%B9%88%E6%87%82%E6%88%91) — 851.9万
31. [王者荣耀瑶霜冬藏皮肤设计解析](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80%E7%91%B6%E9%9C%9C%E5%86%AC%E8%97%8F%E7%9A%AE%E8%82%A4%E8%AE%BE%E8%AE%A1%E8%A7%A3%E6%9E%90) — 843.3万
32. [鲁西南谢厨礼有多讲究](https://www.douyin.com/search/%E9%B2%81%E8%A5%BF%E5%8D%97%E8%B0%A2%E5%8E%A8%E7%A4%BC%E6%9C%89%E5%A4%9A%E8%AE%B2%E7%A9%B6) — 842.6万
33. [是属于女大学生的跨年穿搭](https://www.douyin.com/search/%E6%98%AF%E5%B1%9E%E4%BA%8E%E5%A5%B3%E5%A4%A7%E5%AD%A6%E7%94%9F%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) — 836万
34. [万相之王动画开播](https://www.douyin.com/search/%E4%B8%87%E7%9B%B8%E4%B9%8B%E7%8E%8B%E5%8A%A8%E7%94%BB%E5%BC%80%E6%92%AD) — 832.8万
35. [白小纯时光陀螺转出梦的开端](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%97%B6%E5%85%89%E9%99%80%E8%9E%BA%E8%BD%AC%E5%87%BA%E6%A2%A6%E7%9A%84%E5%BC%80%E7%AB%AF) — 821.3万
36. [心诉受虐孩子自救好戳心](https://www.douyin.com/search/%E5%BF%83%E8%AF%89%E5%8F%97%E8%99%90%E5%AD%A9%E5%AD%90%E8%87%AA%E6%95%91%E5%A5%BD%E6%88%B3%E5%BF%83) — 814.5万
37. [SM新男团XTNS公开](https://www.douyin.com/search/SM%E6%96%B0%E7%94%B7%E5%9B%A2XTNS%E5%85%AC%E5%BC%80) — 807.7万
38. [天菩萨 我做错啥子嘛](https://www.douyin.com/search/%E5%A4%A9%E8%8F%A9%E8%90%A8%20%E6%88%91%E5%81%9A%E9%94%99%E5%95%A5%E5%AD%90%E5%98%9B) — 787.5万
39. [海贼王家居服我是真想要](https://www.douyin.com/search/%E6%B5%B7%E8%B4%BC%E7%8E%8B%E5%AE%B6%E5%B1%85%E6%9C%8D%E6%88%91%E6%98%AF%E7%9C%9F%E6%83%B3%E8%A6%81) — 779.3万
40. [TES官宣JackeyLove离队](https://www.douyin.com/search/TES%E5%AE%98%E5%AE%A3JackeyLove%E7%A6%BB%E9%98%9F) — 775.3万
41. [秋冬不重样的美女感通勤穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E4%B8%8D%E9%87%8D%E6%A0%B7%E7%9A%84%E7%BE%8E%E5%A5%B3%E6%84%9F%E9%80%9A%E5%8B%A4%E7%A9%BF%E6%90%AD) — 773万
42. [刘浩存美顺有股不服输的劲](https://www.douyin.com/search/%E5%88%98%E6%B5%A9%E5%AD%98%E7%BE%8E%E9%A1%BA%E6%9C%89%E8%82%A1%E4%B8%8D%E6%9C%8D%E8%BE%93%E7%9A%84%E5%8A%B2) — 771.7万
43. [CF绿豆杯S2火热开战](https://www.douyin.com/search/CF%E7%BB%BF%E8%B1%86%E6%9D%AFS2%E7%81%AB%E7%83%AD%E5%BC%80%E6%88%98) — 771.4万
44. [马嘉祺新剧跨服聊天](https://www.douyin.com/search/%E9%A9%AC%E5%98%89%E7%A5%BA%E6%96%B0%E5%89%A7%E8%B7%A8%E6%9C%8D%E8%81%8A%E5%A4%A9) — 770.5万
45. [王志猩回村拍vlog展示村里人脉](https://www.douyin.com/search/%E7%8E%8B%E5%BF%97%E7%8C%A9%E5%9B%9E%E6%9D%91%E6%8B%8Dvlog%E5%B1%95%E7%A4%BA%E6%9D%91%E9%87%8C%E4%BA%BA%E8%84%89) — 770万
46. [就这样用小喇叭摇到王嘉尔演唱会](https://www.douyin.com/search/%E5%B0%B1%E8%BF%99%E6%A0%B7%E7%94%A8%E5%B0%8F%E5%96%87%E5%8F%AD%E6%91%87%E5%88%B0%E7%8E%8B%E5%98%89%E5%B0%94%E6%BC%94%E5%94%B1%E4%BC%9A) — 769.1万
47. [冬天的哈尔滨太出片了](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E7%9A%84%E5%93%88%E5%B0%94%E6%BB%A8%E5%A4%AA%E5%87%BA%E7%89%87%E4%BA%86) — 768.5万
48. [那英与海来阿木合唱只要有你](https://www.douyin.com/search/%E9%82%A3%E8%8B%B1%E4%B8%8E%E6%B5%B7%E6%9D%A5%E9%98%BF%E6%9C%A8%E5%90%88%E5%94%B1%E5%8F%AA%E8%A6%81%E6%9C%89%E4%BD%A0) — 768万
49. [蚊子单杀显卡是什么梗](https://www.douyin.com/search/%E8%9A%8A%E5%AD%90%E5%8D%95%E6%9D%80%E6%98%BE%E5%8D%A1%E6%98%AF%E4%BB%80%E4%B9%88%E6%A2%97) — 767.8万
50. [抗体舞抗体一切挑战](https://www.douyin.com/search/%E6%8A%97%E4%BD%93%E8%88%9E%E6%8A%97%E4%BD%93%E4%B8%80%E5%88%87%E6%8C%91%E6%88%98) — 767.7万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-28.md)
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
