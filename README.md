# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-21 14:22**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [女子买18pm被强卖配件当场摔新机](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E4%B9%B018pm%E8%A2%AB%E5%BC%BA%E5%8D%96%E9%85%8D%E4%BB%B6%E5%BD%93%E5%9C%BA%E6%91%94%E6%96%B0%E6%9C%BA%23) — 152.3万 · 热
2. [佘诗曼母亲去世](https://s.weibo.com/weibo?q=%23%E4%BD%98%E8%AF%97%E6%9B%BC%E6%AF%8D%E4%BA%B2%E5%8E%BB%E4%B8%96%23) — 144.1万 · 新
3. [AG领域风波不能一罚了之](https://s.weibo.com/weibo?q=%23AG%E9%A2%86%E5%9F%9F%E9%A3%8E%E6%B3%A2%E4%B8%8D%E8%83%BD%E4%B8%80%E7%BD%9A%E4%BA%86%E4%B9%8B%23) — 117.5万 · 新
4. [PEL 领域](https://s.weibo.com/weibo?q=PEL+%E9%A2%86%E5%9F%9F) — 108.1万 · 新
5. [致敬冰天雪地中的温暖守护](https://s.weibo.com/weibo?q=%23%E8%87%B4%E6%95%AC%E5%86%B0%E5%A4%A9%E9%9B%AA%E5%9C%B0%E4%B8%AD%E7%9A%84%E6%B8%A9%E6%9A%96%E5%AE%88%E6%8A%A4%23) — 106.8万
6. [87版红楼梦晴雯扮演者去世](https://s.weibo.com/weibo?q=%2387%E7%89%88%E7%BA%A2%E6%A5%BC%E6%A2%A6%E6%99%B4%E9%9B%AF%E6%89%AE%E6%BC%94%E8%80%85%E5%8E%BB%E4%B8%96%23) — 104.5万 · 新
7. [我国能源家底更加殷实](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%9B%BD%E8%83%BD%E6%BA%90%E5%AE%B6%E5%BA%95%E6%9B%B4%E5%8A%A0%E6%AE%B7%E5%AE%9E%23) — 100.7万
8. [王楚然座位从第六排到第一排](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E5%BA%A7%E4%BD%8D%E4%BB%8E%E7%AC%AC%E5%85%AD%E6%8E%92%E5%88%B0%E7%AC%AC%E4%B8%80%E6%8E%92%23) — 96.7万 · 热
9. [2026星光大赏VIP之星](https://s.weibo.com/weibo?q=2026%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8FVIP%E4%B9%8B%E6%98%9F) — 94万 · 新
10. [十日终焉](https://s.weibo.com/weibo?q=%E5%8D%81%E6%97%A5%E7%BB%88%E7%84%89) — 93.9万 · 新
11. [花3万多装的楼梯像满地掉头发](https://s.weibo.com/weibo?q=%E8%8A%B13%E4%B8%87%E5%A4%9A%E8%A3%85%E7%9A%84%E6%A5%BC%E6%A2%AF%E5%83%8F%E6%BB%A1%E5%9C%B0%E6%8E%89%E5%A4%B4%E5%8F%91) — 93.7万 · 新
12. [星光大赏](https://s.weibo.com/weibo?q=%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F) — 93.3万 · 盛典
13. [吴小姐韩代发文](https://s.weibo.com/weibo?q=%23%E5%90%B4%E5%B0%8F%E5%A7%90%E9%9F%A9%E4%BB%A3%E5%8F%91%E6%96%87%23) — 93.2万
14. [特朗普夫人发G20合影高市只露头发](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E5%A4%AB%E4%BA%BA%E5%8F%91G20%E5%90%88%E5%BD%B1%E9%AB%98%E5%B8%82%E5%8F%AA%E9%9C%B2%E5%A4%B4%E5%8F%91%23) — 92.8万
15. [张凌赫绷不住了](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E5%87%8C%E8%B5%AB%E7%BB%B7%E4%B8%8D%E4%BD%8F%E4%BA%86%23) — 92.7万 · 新
16. [沈腾黄景瑜知道自己闯祸了吗](https://s.weibo.com/weibo?q=%E6%B2%88%E8%85%BE%E9%BB%84%E6%99%AF%E7%91%9C%E7%9F%A5%E9%81%93%E8%87%AA%E5%B7%B1%E9%97%AF%E7%A5%B8%E4%BA%86%E5%90%97) — 92.3万 · 新
17. [找对象千万不能找岁数大的](https://s.weibo.com/weibo?q=%E6%89%BE%E5%AF%B9%E8%B1%A1%E5%8D%83%E4%B8%87%E4%B8%8D%E8%83%BD%E6%89%BE%E5%B2%81%E6%95%B0%E5%A4%A7%E7%9A%84) — 89.5万 · 新
18. [林允摔倒台下艺人的反应](https://s.weibo.com/weibo?q=%23%E6%9E%97%E5%85%81%E6%91%94%E5%80%92%E5%8F%B0%E4%B8%8B%E8%89%BA%E4%BA%BA%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 84.8万 · 热
19. [冬天空调开22度比30度更暖和](https://s.weibo.com/weibo?q=%23%E5%86%AC%E5%A4%A9%E7%A9%BA%E8%B0%83%E5%BC%8022%E5%BA%A6%E6%AF%9430%E5%BA%A6%E6%9B%B4%E6%9A%96%E5%92%8C%23) — 76.6万
20. [发1.8亿老板辞退嫌母丑员工](https://s.weibo.com/weibo?q=%23%E5%8F%911.8%E4%BA%BF%E8%80%81%E6%9D%BF%E8%BE%9E%E9%80%80%E5%AB%8C%E6%AF%8D%E4%B8%91%E5%91%98%E5%B7%A5%23) — 68.7万 · 热
21. [花稚](https://s.weibo.com/weibo?q=%E8%8A%B1%E7%A8%9A) — 66.2万 · 新
22. [考研](https://s.weibo.com/weibo?q=%E8%80%83%E7%A0%94) — 64.9万 · 新
23. [曼联](https://s.weibo.com/weibo?q=%E6%9B%BC%E8%81%94) — 63.9万 · 新
24. [把试管婴儿当缺陷非蠢即坏](https://s.weibo.com/weibo?q=%23%E6%8A%8A%E8%AF%95%E7%AE%A1%E5%A9%B4%E5%84%BF%E5%BD%93%E7%BC%BA%E9%99%B7%E9%9D%9E%E8%A0%A2%E5%8D%B3%E5%9D%8F%23) — 62.5万
25. [我国培育壮大高质量发展增长极](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%9B%BD%E5%9F%B9%E8%82%B2%E5%A3%AE%E5%A4%A7%E9%AB%98%E8%B4%A8%E9%87%8F%E5%8F%91%E5%B1%95%E5%A2%9E%E9%95%BF%E6%9E%81%23) — 61.7万
26. [鞠婧祎孙千聊天孟子义在旁边嘟嘴](https://s.weibo.com/weibo?q=%23%E9%9E%A0%E5%A9%A7%E7%A5%8E%E5%AD%99%E5%8D%83%E8%81%8A%E5%A4%A9%E5%AD%9F%E5%AD%90%E4%B9%89%E5%9C%A8%E6%97%81%E8%BE%B9%E5%98%9F%E5%98%B4%23) — 60.9万 · 新
27. [一份网约车订单被转4手抽成超35%](https://s.weibo.com/weibo?q=%23%E4%B8%80%E4%BB%BD%E7%BD%91%E7%BA%A6%E8%BD%A6%E8%AE%A2%E5%8D%95%E8%A2%AB%E8%BD%AC4%E6%89%8B%E6%8A%BD%E6%88%90%E8%B6%8535%25%23) — 60.2万 · 新
28. [这哥们娶个戏精又生个戏精](https://s.weibo.com/weibo?q=%E8%BF%99%E5%93%A5%E4%BB%AC%E5%A8%B6%E4%B8%AA%E6%88%8F%E7%B2%BE%E5%8F%88%E7%94%9F%E4%B8%AA%E6%88%8F%E7%B2%BE) — 59.9万 · 新
29. [Anthropic引众怒](https://s.weibo.com/weibo?q=%23Anthropic%E5%BC%95%E4%BC%97%E6%80%92%23) — 59.4万 · 新
30. [AG领域道歉](https://s.weibo.com/weibo?q=%23AG%E9%A2%86%E5%9F%9F%E9%81%93%E6%AD%89%23) — 58.2万
31. [黄景瑜沈腾看见林一的反应](https://s.weibo.com/weibo?q=%23%E9%BB%84%E6%99%AF%E7%91%9C%E6%B2%88%E8%85%BE%E7%9C%8B%E8%A7%81%E6%9E%97%E4%B8%80%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 56.9万 · 新
32. [田曦薇 星光演员](https://s.weibo.com/weibo?q=%E7%94%B0%E6%9B%A6%E8%96%87+%E6%98%9F%E5%85%89%E6%BC%94%E5%91%98) — 50.3万 · 盛典
33. [宗馥莉单飞推新品牌目标300亿](https://s.weibo.com/weibo?q=%E5%AE%97%E9%A6%A5%E8%8E%89%E5%8D%95%E9%A3%9E%E6%8E%A8%E6%96%B0%E5%93%81%E7%89%8C%E7%9B%AE%E6%A0%87300%E4%BA%BF) — 50.2万
34. [AG领域被禁赛](https://s.weibo.com/weibo?q=%23AG%E9%A2%86%E5%9F%9F%E8%A2%AB%E7%A6%81%E8%B5%9B%23) — 50.2万
35. [立春除夕春节三连下次在2084年](https://s.weibo.com/weibo?q=%23%E7%AB%8B%E6%98%A5%E9%99%A4%E5%A4%95%E6%98%A5%E8%8A%82%E4%B8%89%E8%BF%9E%E4%B8%8B%E6%AC%A1%E5%9C%A82084%E5%B9%B4%23) — 47.3万
36. [章莹颖父亲透露凶手家到处都是血](https://s.weibo.com/weibo?q=%23%E7%AB%A0%E8%8E%B9%E9%A2%96%E7%88%B6%E4%BA%B2%E9%80%8F%E9%9C%B2%E5%87%B6%E6%89%8B%E5%AE%B6%E5%88%B0%E5%A4%84%E9%83%BD%E6%98%AF%E8%A1%80%23) — 46.2万
37. [伞稚](https://s.weibo.com/weibo?q=%E4%BC%9E%E7%A8%9A) — 45.5万 · 新
38. [宫百万](https://s.weibo.com/weibo?q=%E5%AE%AB%E7%99%BE%E4%B8%87) — 45万
39. [女子租房燃气爆炸离世家属索赔被拒](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E7%A7%9F%E6%88%BF%E7%87%83%E6%B0%94%E7%88%86%E7%82%B8%E7%A6%BB%E4%B8%96%E5%AE%B6%E5%B1%9E%E7%B4%A2%E8%B5%94%E8%A2%AB%E6%8B%92%23) — 44.1万 · 新
40. [黑龙江省纪委监委已对5人采取留置措施](https://s.weibo.com/weibo?q=%23%E9%BB%91%E9%BE%99%E6%B1%9F%E7%9C%81%E7%BA%AA%E5%A7%94%E7%9B%91%E5%A7%94%E5%B7%B2%E5%AF%B95%E4%BA%BA%E9%87%87%E5%8F%96%E7%95%99%E7%BD%AE%E6%8E%AA%E6%96%BD%23) — 43.6万
41. [AG领域强硬回应念ID](https://s.weibo.com/weibo?q=AG%E9%A2%86%E5%9F%9F%E5%BC%BA%E7%A1%AC%E5%9B%9E%E5%BA%94%E5%BF%B5ID) — 43万 · 新
42. [领域粉丝群回应](https://s.weibo.com/weibo?q=%23%E9%A2%86%E5%9F%9F%E7%B2%89%E4%B8%9D%E7%BE%A4%E5%9B%9E%E5%BA%94%23) — 41.5万
43. [白小纯进组了](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E8%BF%9B%E7%BB%84%E4%BA%86%23) — 33.2万
44. [东方卫视跨年有肖战杨紫](https://s.weibo.com/weibo?q=%23%E4%B8%9C%E6%96%B9%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%9C%89%E8%82%96%E6%88%98%E6%9D%A8%E7%B4%AB%23) — 32.8万 · 晚会
45. [AG领域事件处罚该看事实还是情绪](https://s.weibo.com/weibo?q=%23AG%E9%A2%86%E5%9F%9F%E4%BA%8B%E4%BB%B6%E5%A4%84%E7%BD%9A%E8%AF%A5%E7%9C%8B%E4%BA%8B%E5%AE%9E%E8%BF%98%E6%98%AF%E6%83%85%E7%BB%AA%23) — 29.5万
46. [胡先煦李宛妲是圈内公开了吧](https://s.weibo.com/weibo?q=%23%E8%83%A1%E5%85%88%E7%85%A6%E6%9D%8E%E5%AE%9B%E5%A6%B2%E6%98%AF%E5%9C%88%E5%86%85%E5%85%AC%E5%BC%80%E4%BA%86%E5%90%A7%23) — 29.5万 · 新
47. [多个头部吃播被禁言](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E4%B8%AA%E5%A4%B4%E9%83%A8%E5%90%83%E6%92%AD%E8%A2%AB%E7%A6%81%E8%A8%80%23) — 29.5万
48. [五个上海人却无法成为朋友](https://s.weibo.com/weibo?q=%E4%BA%94%E4%B8%AA%E4%B8%8A%E6%B5%B7%E4%BA%BA%E5%8D%B4%E6%97%A0%E6%B3%95%E6%88%90%E4%B8%BA%E6%9C%8B%E5%8F%8B) — 29.5万
49. [周佑凌回应和前女友传闻](https://s.weibo.com/weibo?q=%23%E5%91%A8%E4%BD%91%E5%87%8C%E5%9B%9E%E5%BA%94%E5%92%8C%E5%89%8D%E5%A5%B3%E5%8F%8B%E4%BC%A0%E9%97%BB%23) — 29.4万
50. [上海打车新规下的司机与乘客](https://s.weibo.com/weibo?q=%E4%B8%8A%E6%B5%B7%E6%89%93%E8%BD%A6%E6%96%B0%E8%A7%84%E4%B8%8B%E7%9A%84%E5%8F%B8%E6%9C%BA%E4%B8%8E%E4%B9%98%E5%AE%A2) — 29.4万 · 新

### 抖音

1. [跨年烟花去哪看](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E7%83%9F%E8%8A%B1%E5%8E%BB%E5%93%AA%E7%9C%8B) — 1239.5万
2. [冬至就爱这一口糯叽叽](https://www.douyin.com/search/%E5%86%AC%E8%87%B3%E5%B0%B1%E7%88%B1%E8%BF%99%E4%B8%80%E5%8F%A3%E7%B3%AF%E5%8F%BD%E5%8F%BD) — 1233.6万
3. [吴宜泽9:3击败周跃龙夺冠](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD9:3%E5%87%BB%E8%B4%A5%E5%91%A8%E8%B7%83%E9%BE%99%E5%A4%BA%E5%86%A0) — 1213.2万
4. [沙超杯利雅得胜利vs拉斯永恒](https://www.douyin.com/search/%E6%B2%99%E8%B6%85%E6%9D%AF%E5%88%A9%E9%9B%85%E5%BE%97%E8%83%9C%E5%88%A9vs%E6%8B%89%E6%96%AF%E6%B0%B8%E6%81%92) — 1210.7万
5. [六张网培育经济新动能](https://www.douyin.com/search/%E5%85%AD%E5%BC%A0%E7%BD%91%E5%9F%B9%E8%82%B2%E7%BB%8F%E6%B5%8E%E6%96%B0%E5%8A%A8%E8%83%BD) — 1210万
6. [87版红楼梦晴雯扮演者安雯去世](https://www.douyin.com/search/87%E7%89%88%E7%BA%A2%E6%A5%BC%E6%A2%A6%E6%99%B4%E9%9B%AF%E6%89%AE%E6%BC%94%E8%80%85%E5%AE%89%E9%9B%AF%E5%8E%BB%E4%B8%96) — 1195.1万
7. [我国投资结构不断优化](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E6%8A%95%E8%B5%84%E7%BB%93%E6%9E%84%E4%B8%8D%E6%96%AD%E4%BC%98%E5%8C%96) — 1141.3万
8. [冬至最想吃的饺子belike](https://www.douyin.com/search/%E5%86%AC%E8%87%B3%E6%9C%80%E6%83%B3%E5%90%83%E7%9A%84%E9%A5%BA%E5%AD%90belike) — 1140.5万
9. [阿森纳3:2击败曼联](https://www.douyin.com/search/%E9%98%BF%E6%A3%AE%E7%BA%B33:2%E5%87%BB%E8%B4%A5%E6%9B%BC%E8%81%94) — 1110.1万
10. [不小心拍出了人生街拍](https://www.douyin.com/search/%E4%B8%8D%E5%B0%8F%E5%BF%83%E6%8B%8D%E5%87%BA%E4%BA%86%E4%BA%BA%E7%94%9F%E8%A1%97%E6%8B%8D) — 1051.6万
11. [勇士116:101逆转雄鹿](https://www.douyin.com/search/%E5%8B%87%E5%A3%AB116:101%E9%80%86%E8%BD%AC%E9%9B%84%E9%B9%BF) — 1050.6万
12. [江寻千学习竹海飞人](https://www.douyin.com/search/%E6%B1%9F%E5%AF%BB%E5%8D%83%E5%AD%A6%E4%B9%A0%E7%AB%B9%E6%B5%B7%E9%A3%9E%E4%BA%BA) — 1050.5万
13. [年末聚会穿搭没有对手](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E8%81%9A%E4%BC%9A%E7%A9%BF%E6%90%AD%E6%B2%A1%E6%9C%89%E5%AF%B9%E6%89%8B) — 1050.4万
14. [考研数学结束](https://www.douyin.com/search/%E8%80%83%E7%A0%94%E6%95%B0%E5%AD%A6%E7%BB%93%E6%9D%9F) — 1045.2万
15. [全网沦陷雪中悍刀行](https://www.douyin.com/search/%E5%85%A8%E7%BD%91%E6%B2%A6%E9%99%B7%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C) — 976.2万
16. [今年考研数学难吗](https://www.douyin.com/search/%E4%BB%8A%E5%B9%B4%E8%80%83%E7%A0%94%E6%95%B0%E5%AD%A6%E9%9A%BE%E5%90%97) — 968.4万
17. [这届网友开始自己手搓春晚短片](https://www.douyin.com/search/%E8%BF%99%E5%B1%8A%E7%BD%91%E5%8F%8B%E5%BC%80%E5%A7%8B%E8%87%AA%E5%B7%B1%E6%89%8B%E6%90%93%E6%98%A5%E6%99%9A%E7%9F%AD%E7%89%87) — 958.1万
18. [湖远行挑战南极大陆骑行探险](https://www.douyin.com/search/%E6%B9%96%E8%BF%9C%E8%A1%8C%E6%8C%91%E6%88%98%E5%8D%97%E6%9E%81%E5%A4%A7%E9%99%86%E9%AA%91%E8%A1%8C%E6%8E%A2%E9%99%A9) — 941.5万
19. [A股三大指数集体上涨](https://www.douyin.com/search/A%E8%82%A1%E4%B8%89%E5%A4%A7%E6%8C%87%E6%95%B0%E9%9B%86%E4%BD%93%E4%B8%8A%E6%B6%A8) — 933.3万
20. [晴西湖雨西湖又见雪西湖](https://www.douyin.com/search/%E6%99%B4%E8%A5%BF%E6%B9%96%E9%9B%A8%E8%A5%BF%E6%B9%96%E5%8F%88%E8%A7%81%E9%9B%AA%E8%A5%BF%E6%B9%96) — 932.1万
21. [AG领域直播念不雅ID被处罚](https://www.douyin.com/search/AG%E9%A2%86%E5%9F%9F%E7%9B%B4%E6%92%AD%E5%BF%B5%E4%B8%8D%E9%9B%85ID%E8%A2%AB%E5%A4%84%E7%BD%9A) — 929.6万
22. [火影妖怪自来也PV及初爆料](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%A6%96%E6%80%AA%E8%87%AA%E6%9D%A5%E4%B9%9FPV%E5%8F%8A%E5%88%9D%E7%88%86%E6%96%99) — 929.1万
23. [视力谣言辨一辨](https://www.douyin.com/search/%E8%A7%86%E5%8A%9B%E8%B0%A3%E8%A8%80%E8%BE%A8%E4%B8%80%E8%BE%A8) — 927.2万
24. [用一篇长文回顾我的2026](https://www.douyin.com/search/%E7%94%A8%E4%B8%80%E7%AF%87%E9%95%BF%E6%96%87%E5%9B%9E%E9%A1%BE%E6%88%91%E7%9A%842026) — 926.9万
25. [永劫无间凡人修仙传联动](https://www.douyin.com/search/%E6%B0%B8%E5%8A%AB%E6%97%A0%E9%97%B4%E5%87%A1%E4%BA%BA%E4%BF%AE%E4%BB%99%E4%BC%A0%E8%81%94%E5%8A%A8) — 925.4万
26. [心诉方蕙指认男友是帮凶](https://www.douyin.com/search/%E5%BF%83%E8%AF%89%E6%96%B9%E8%95%99%E6%8C%87%E8%AE%A4%E7%94%B7%E5%8F%8B%E6%98%AF%E5%B8%AE%E5%87%B6) — 925.3万
27. [王楚然黄景瑜同台领奖](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E7%84%B6%E9%BB%84%E6%99%AF%E7%91%9C%E5%90%8C%E5%8F%B0%E9%A2%86%E5%A5%96) — 924.6万
28. [说出你的跨年愿望吧](https://www.douyin.com/search/%E8%AF%B4%E5%87%BA%E4%BD%A0%E7%9A%84%E8%B7%A8%E5%B9%B4%E6%84%BF%E6%9C%9B%E5%90%A7) — 924.6万
29. [抖音非遗年终大赏来了](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E9%9D%9E%E9%81%97%E5%B9%B4%E7%BB%88%E5%A4%A7%E8%B5%8F%E6%9D%A5%E4%BA%86) — 923.1万
30. [抖王杯S3正赛开打](https://www.douyin.com/search/%E6%8A%96%E7%8E%8B%E6%9D%AFS3%E6%AD%A3%E8%B5%9B%E5%BC%80%E6%89%93) — 922.9万
31. [上海交通委回应清退网约车传闻](https://www.douyin.com/search/%E4%B8%8A%E6%B5%B7%E4%BA%A4%E9%80%9A%E5%A7%94%E5%9B%9E%E5%BA%94%E6%B8%85%E9%80%80%E7%BD%91%E7%BA%A6%E8%BD%A6%E4%BC%A0%E9%97%BB) — 916万
32. [60人涉宰销病猪被采取强制措施](https://www.douyin.com/search/60%E4%BA%BA%E6%B6%89%E5%AE%B0%E9%94%80%E7%97%85%E7%8C%AA%E8%A2%AB%E9%87%87%E5%8F%96%E5%BC%BA%E5%88%B6%E6%8E%AA%E6%96%BD) — 914.8万
33. [刘德华香港演唱会直拍](https://www.douyin.com/search/%E5%88%98%E5%BE%B7%E5%8D%8E%E9%A6%99%E6%B8%AF%E6%BC%94%E5%94%B1%E4%BC%9A%E7%9B%B4%E6%8B%8D) — 910.2万
34. [歌手伍佳丽病逝年仅40岁](https://www.douyin.com/search/%E6%AD%8C%E6%89%8B%E4%BC%8D%E4%BD%B3%E4%B8%BD%E7%97%85%E9%80%9D%E5%B9%B4%E4%BB%8540%E5%B2%81) — 909.7万
35. [全世界都抢着和喜羊羊联名](https://www.douyin.com/search/%E5%85%A8%E4%B8%96%E7%95%8C%E9%83%BD%E6%8A%A2%E7%9D%80%E5%92%8C%E5%96%9C%E7%BE%8A%E7%BE%8A%E8%81%94%E5%90%8D) — 902.7万
36. [周深获星光大赏年度歌手](https://www.douyin.com/search/%E5%91%A8%E6%B7%B1%E8%8E%B7%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E5%B9%B4%E5%BA%A6%E6%AD%8C%E6%89%8B) — 898.3万
37. [谁能拒绝一锅热乎乎的美食](https://www.douyin.com/search/%E8%B0%81%E8%83%BD%E6%8B%92%E7%BB%9D%E4%B8%80%E9%94%85%E7%83%AD%E4%B9%8E%E4%B9%8E%E7%9A%84%E7%BE%8E%E9%A3%9F) — 897.6万
38. [新年将至手势舞](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E5%B0%86%E8%87%B3%E6%89%8B%E5%8A%BF%E8%88%9E) — 897.6万
39. [一条视频了解复联5所有角色](https://www.douyin.com/search/%E4%B8%80%E6%9D%A1%E8%A7%86%E9%A2%91%E4%BA%86%E8%A7%A3%E5%A4%8D%E8%81%945%E6%89%80%E6%9C%89%E8%A7%92%E8%89%B2) — 895万
40. [一口麻辣面爱上沈阳烟火气](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E9%BA%BB%E8%BE%A3%E9%9D%A2%E7%88%B1%E4%B8%8A%E6%B2%88%E9%98%B3%E7%83%9F%E7%81%AB%E6%B0%94) — 890.7万
41. [文王雨中再玩街拍改签梗](https://www.douyin.com/search/%E6%96%87%E7%8E%8B%E9%9B%A8%E4%B8%AD%E5%86%8D%E7%8E%A9%E8%A1%97%E6%8B%8D%E6%94%B9%E7%AD%BE%E6%A2%97) — 881.6万
42. [m0NESY官宣入驻抖音](https://www.douyin.com/search/m0NESY%E5%AE%98%E5%AE%A3%E5%85%A5%E9%A9%BB%E6%8A%96%E9%9F%B3) — 875.4万
43. [围巾万能百搭系法](https://www.douyin.com/search/%E5%9B%B4%E5%B7%BE%E4%B8%87%E8%83%BD%E7%99%BE%E6%90%AD%E7%B3%BB%E6%B3%95) — 873.1万
44. [考研408到底有多难](https://www.douyin.com/search/%E8%80%83%E7%A0%94408%E5%88%B0%E5%BA%95%E6%9C%89%E5%A4%9A%E9%9A%BE) — 863.7万
45. [中国选手提前包揽苏格兰赛冠亚军](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E9%80%89%E6%89%8B%E6%8F%90%E5%89%8D%E5%8C%85%E6%8F%BD%E8%8B%8F%E6%A0%BC%E5%85%B0%E8%B5%9B%E5%86%A0%E4%BA%9A%E5%86%9B) — 855.8万
46. [虞书欣低饱和色系裙子完全公主](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%BD%8E%E9%A5%B1%E5%92%8C%E8%89%B2%E7%B3%BB%E8%A3%99%E5%AD%90%E5%AE%8C%E5%85%A8%E5%85%AC%E4%B8%BB) — 855.2万
47. [火箭客场106:108不敌猛龙](https://www.douyin.com/search/%E7%81%AB%E7%AE%AD%E5%AE%A2%E5%9C%BA106:108%E4%B8%8D%E6%95%8C%E7%8C%9B%E9%BE%99) — 854.5万
48. [佘诗曼母亲抗癌五年离世](https://www.douyin.com/search/%E4%BD%98%E8%AF%97%E6%9B%BC%E6%AF%8D%E4%BA%B2%E6%8A%97%E7%99%8C%E4%BA%94%E5%B9%B4%E7%A6%BB%E4%B8%96) — 839.1万
49. [地球团星光大赏走秀](https://www.douyin.com/search/%E5%9C%B0%E7%90%83%E5%9B%A2%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E8%B5%B0%E7%A7%80) — 838.2万
50. [周佑凌徐绿杨星光大赏超甜售后](https://www.douyin.com/search/%E5%91%A8%E4%BD%91%E5%87%8C%E5%BE%90%E7%BB%BF%E6%9D%A8%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E8%B6%85%E7%94%9C%E5%94%AE%E5%90%8E) — 835.6万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-21.md)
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
