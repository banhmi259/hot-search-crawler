# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-05 16:29**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [沈海高速起火货车司机已被控制](https://s.weibo.com/weibo?q=%23%E6%B2%88%E6%B5%B7%E9%AB%98%E9%80%9F%E8%B5%B7%E7%81%AB%E8%B4%A7%E8%BD%A6%E5%8F%B8%E6%9C%BA%E5%B7%B2%E8%A2%AB%E6%8E%A7%E5%88%B6%23) — 439万 · 新
2. [尖叫之夜红毯](https://s.weibo.com/weibo?q=%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E7%BA%A2%E6%AF%AF) — 266.9万 · 新
3. [福鼎隧道事故涉事司机或适用重刑](https://s.weibo.com/weibo?q=%23%E7%A6%8F%E9%BC%8E%E9%9A%A7%E9%81%93%E4%BA%8B%E6%95%85%E6%B6%89%E4%BA%8B%E5%8F%B8%E6%9C%BA%E6%88%96%E9%80%82%E7%94%A8%E9%87%8D%E5%88%91%23) — 233.5万 · 新
4. [第一次看到抑郁症发病全过程](https://s.weibo.com/weibo?q=%23%E7%AC%AC%E4%B8%80%E6%AC%A1%E7%9C%8B%E5%88%B0%E6%8A%91%E9%83%81%E7%97%87%E5%8F%91%E7%97%85%E5%85%A8%E8%BF%87%E7%A8%8B%23) — 154.5万 · 热
5. [小林制药毒保健品已致数百人死亡](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E6%9E%97%E5%88%B6%E8%8D%AF%E6%AF%92%E4%BF%9D%E5%81%A5%E5%93%81%E5%B7%B2%E8%87%B4%E6%95%B0%E7%99%BE%E4%BA%BA%E6%AD%BB%E4%BA%A1%23) — 106.6万 · 热
6. [当前中国经济问答](https://s.weibo.com/weibo?q=%23%E5%BD%93%E5%89%8D%E4%B8%AD%E5%9B%BD%E7%BB%8F%E6%B5%8E%E9%97%AE%E7%AD%94%23) — 95.2万
7. [中国经济新动能加速汇聚](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E7%BB%8F%E6%B5%8E%E6%96%B0%E5%8A%A8%E8%83%BD%E5%8A%A0%E9%80%9F%E6%B1%87%E8%81%9A%23) — 83.2万
8. [尖叫之夜杨紫C位](https://s.weibo.com/weibo?q=%23%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E6%9D%A8%E7%B4%ABC%E4%BD%8D%23) — 82.2万 · 盛典
9. [尖叫之夜获奖名单预测](https://s.weibo.com/weibo?q=%23%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E8%8E%B7%E5%A5%96%E5%90%8D%E5%8D%95%E9%A2%84%E6%B5%8B%23) — 78.8万 · 新
10. [12岁少年踩断华人厨师气管](https://s.weibo.com/weibo?q=%2312%E5%B2%81%E5%B0%91%E5%B9%B4%E8%B8%A9%E6%96%AD%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%E6%B0%94%E7%AE%A1%23) — 71.1万
11. [对沈海高速隧道起火事故挂牌督办](https://s.weibo.com/weibo?q=%23%E5%AF%B9%E6%B2%88%E6%B5%B7%E9%AB%98%E9%80%9F%E9%9A%A7%E9%81%93%E8%B5%B7%E7%81%AB%E4%BA%8B%E6%95%85%E6%8C%82%E7%89%8C%E7%9D%A3%E5%8A%9E%23) — 68.1万 · 新
12. [探访海南热带雨林国家公园](https://s.weibo.com/weibo?q=%23%E6%8E%A2%E8%AE%BF%E6%B5%B7%E5%8D%97%E7%83%AD%E5%B8%A6%E9%9B%A8%E6%9E%97%E5%9B%BD%E5%AE%B6%E5%85%AC%E5%9B%AD%23) — 60.3万
13. [比尔盖茨炮轰马斯克](https://s.weibo.com/weibo?q=%23%E6%AF%94%E5%B0%94%E7%9B%96%E8%8C%A8%E7%82%AE%E8%BD%B0%E9%A9%AC%E6%96%AF%E5%85%8B%23) — 50万
14. [腾讯向员工致歉](https://s.weibo.com/weibo?q=%23%E8%85%BE%E8%AE%AF%E5%90%91%E5%91%98%E5%B7%A5%E8%87%B4%E6%AD%89%23) — 49.9万
15. [沈海高速伤员多为吸入性损伤](https://s.weibo.com/weibo?q=%23%E6%B2%88%E6%B5%B7%E9%AB%98%E9%80%9F%E4%BC%A4%E5%91%98%E5%A4%9A%E4%B8%BA%E5%90%B8%E5%85%A5%E6%80%A7%E6%8D%9F%E4%BC%A4%23) — 46.7万 · 新
16. [曝尖叫之夜很多人行程原因不走红毯](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%BE%88%E5%A4%9A%E4%BA%BA%E8%A1%8C%E7%A8%8B%E5%8E%9F%E5%9B%A0%E4%B8%8D%E8%B5%B0%E7%BA%A2%E6%AF%AF%23) — 46.5万 · 新
17. [王楚然说和白敬亭撑一把伞淋了一路](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E8%AF%B4%E5%92%8C%E7%99%BD%E6%95%AC%E4%BA%AD%E6%92%91%E4%B8%80%E6%8A%8A%E4%BC%9E%E6%B7%8B%E4%BA%86%E4%B8%80%E8%B7%AF%23) — 46.4万 · 综艺
18. [马斯克回应中国厨师纽约地铁被打死](https://s.weibo.com/weibo?q=%E9%A9%AC%E6%96%AF%E5%85%8B%E5%9B%9E%E5%BA%94%E4%B8%AD%E5%9B%BD%E5%8E%A8%E5%B8%88%E7%BA%BD%E7%BA%A6%E5%9C%B0%E9%93%81%E8%A2%AB%E6%89%93%E6%AD%BB) — 45.8万 · 新
19. [VOGUE编辑内涵杨幂](https://s.weibo.com/weibo?q=VOGUE%E7%BC%96%E8%BE%91%E5%86%85%E6%B6%B5%E6%9D%A8%E5%B9%82) — 45.7万 · 新
20. [体坛](https://s.weibo.com/weibo?q=%E4%BD%93%E5%9D%9B) — 45.5万
21. [文吉儿撞掉马天宇的包](https://s.weibo.com/weibo?q=%23%E6%96%87%E5%90%89%E5%84%BF%E6%92%9E%E6%8E%89%E9%A9%AC%E5%A4%A9%E5%AE%87%E7%9A%84%E5%8C%85%23) — 45.3万 · 热
22. [陈丽君片场数次摇头拒加戏](https://s.weibo.com/weibo?q=%E9%99%88%E4%B8%BD%E5%90%9B%E7%89%87%E5%9C%BA%E6%95%B0%E6%AC%A1%E6%91%87%E5%A4%B4%E6%8B%92%E5%8A%A0%E6%88%8F) — 45.1万 · 新
23. [老一辈吃尽时代红利的松弛感](https://s.weibo.com/weibo?q=%E8%80%81%E4%B8%80%E8%BE%88%E5%90%83%E5%B0%BD%E6%97%B6%E4%BB%A3%E7%BA%A2%E5%88%A9%E7%9A%84%E6%9D%BE%E5%BC%9B%E6%84%9F) — 44.8万 · 热
24. [VOGUE编辑自曝黑女星五年](https://s.weibo.com/weibo?q=%23VOGUE%E7%BC%96%E8%BE%91%E8%87%AA%E6%9B%9D%E9%BB%91%E5%A5%B3%E6%98%9F%E4%BA%94%E5%B9%B4%23) — 44.6万 · 新
25. [徐若晗公主礼](https://s.weibo.com/weibo?q=%E5%BE%90%E8%8B%A5%E6%99%97%E5%85%AC%E4%B8%BB%E7%A4%BC) — 44.3万 · 新
26. [天霸](https://s.weibo.com/weibo?q=%E5%A4%A9%E9%9C%B8) — 44.2万
27. [陈震实测特斯拉FSD疾驰模式](https://s.weibo.com/weibo?q=%E9%99%88%E9%9C%87%E5%AE%9E%E6%B5%8B%E7%89%B9%E6%96%AF%E6%8B%89FSD%E7%96%BE%E9%A9%B0%E6%A8%A1%E5%BC%8F) — 44万
28. [唐嫣新剧一个月房贷还八万](https://s.weibo.com/weibo?q=%23%E5%94%90%E5%AB%A3%E6%96%B0%E5%89%A7%E4%B8%80%E4%B8%AA%E6%9C%88%E6%88%BF%E8%B4%B7%E8%BF%98%E5%85%AB%E4%B8%87%23) — 43.9万 · 新
29. [马思纯结婚张晚意只出200份子钱](https://s.weibo.com/weibo?q=%23%E9%A9%AC%E6%80%9D%E7%BA%AF%E7%BB%93%E5%A9%9A%E5%BC%A0%E6%99%9A%E6%84%8F%E5%8F%AA%E5%87%BA200%E4%BB%BD%E5%AD%90%E9%92%B1%23) — 43.7万 · 热
30. [女孩恋爱3年分手遭仅退款](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%A9%E6%81%8B%E7%88%B13%E5%B9%B4%E5%88%86%E6%89%8B%E9%81%AD%E4%BB%85%E9%80%80%E6%AC%BE%23) — 43.6万 · 新
31. [哥哥给妹妹70万买房嫂子不同意](https://s.weibo.com/weibo?q=%E5%93%A5%E5%93%A5%E7%BB%99%E5%A6%B9%E5%A6%B970%E4%B8%87%E4%B9%B0%E6%88%BF%E5%AB%82%E5%AD%90%E4%B8%8D%E5%90%8C%E6%84%8F) — 43.2万
32. [无畏尾少踏步来了](https://s.weibo.com/weibo?q=%23%E6%97%A0%E7%95%8F%E5%B0%BE%E5%B0%91%E8%B8%8F%E6%AD%A5%E6%9D%A5%E4%BA%86%23) — 43.1万 · 新
33. [VOGUE mean成这样](https://s.weibo.com/weibo?q=VOGUE+mean%E6%88%90%E8%BF%99%E6%A0%B7) — 42.8万 · 新
34. [爱奇艺尖叫之夜绿毯](https://s.weibo.com/weibo?q=%23%E7%88%B1%E5%A5%87%E8%89%BA%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E7%BB%BF%E6%AF%AF%23) — 42.7万 · 新
35. [疑似VOGUE另一个编辑聊天记录](https://s.weibo.com/weibo?q=%23%E7%96%91%E4%BC%BCVOGUE%E5%8F%A6%E4%B8%80%E4%B8%AA%E7%BC%96%E8%BE%91%E8%81%8A%E5%A4%A9%E8%AE%B0%E5%BD%95%23) — 42.4万 · 热
36. [尖叫之夜](https://s.weibo.com/weibo?q=%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C) — 42.2万 · 盛典
37. [一代人有一代人的存钱方式](https://s.weibo.com/weibo?q=%E4%B8%80%E4%BB%A3%E4%BA%BA%E6%9C%89%E4%B8%80%E4%BB%A3%E4%BA%BA%E7%9A%84%E5%AD%98%E9%92%B1%E6%96%B9%E5%BC%8F) — 42万 · 新
38. [一张丑猫照被拍到1.7万元](https://s.weibo.com/weibo?q=%23%E4%B8%80%E5%BC%A0%E4%B8%91%E7%8C%AB%E7%85%A7%E8%A2%AB%E6%8B%8D%E5%88%B01.7%E4%B8%87%E5%85%83%23) — 41.8万 · 新
39. [娜扎都这么瘦了还被勒成这样](https://s.weibo.com/weibo?q=%23%E5%A8%9C%E6%89%8E%E9%83%BD%E8%BF%99%E4%B9%88%E7%98%A6%E4%BA%86%E8%BF%98%E8%A2%AB%E5%8B%92%E6%88%90%E8%BF%99%E6%A0%B7%23) — 41.7万 · 新
40. [TEC首局19杀吃鸡](https://s.weibo.com/weibo?q=%23TEC%E9%A6%96%E5%B1%8019%E6%9D%80%E5%90%83%E9%B8%A1%23) — 41.4万 · 新
41. [青稚训练赛六万人看](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E8%AE%AD%E7%BB%83%E8%B5%9B%E5%85%AD%E4%B8%87%E4%BA%BA%E7%9C%8B%23) — 41.3万 · 新
42. [时代少年团C位放的是刘耀文照片](https://s.weibo.com/weibo?q=%23%E6%97%B6%E4%BB%A3%E5%B0%91%E5%B9%B4%E5%9B%A2C%E4%BD%8D%E6%94%BE%E7%9A%84%E6%98%AF%E5%88%98%E8%80%80%E6%96%87%E7%85%A7%E7%89%87%23) — 40.9万
43. [残疾女儿不愿相亲被亲生父母抽打](https://s.weibo.com/weibo?q=%23%E6%AE%8B%E7%96%BE%E5%A5%B3%E5%84%BF%E4%B8%8D%E6%84%BF%E7%9B%B8%E4%BA%B2%E8%A2%AB%E4%BA%B2%E7%94%9F%E7%88%B6%E6%AF%8D%E6%8A%BD%E6%89%93%23) — 40.7万 · 新
44. [辣堡经常瞧不起素人](https://s.weibo.com/weibo?q=%23%E8%BE%A3%E5%A0%A1%E7%BB%8F%E5%B8%B8%E7%9E%A7%E4%B8%8D%E8%B5%B7%E7%B4%A0%E4%BA%BA%23) — 40.5万
45. [霍启山娜然婚礼邀请函](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E5%A9%9A%E7%A4%BC%E9%82%80%E8%AF%B7%E5%87%BD%23) — 40.2万 · 热
46. [白鹿尖叫之夜准备数百份奶茶菠萝包](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%87%86%E5%A4%87%E6%95%B0%E7%99%BE%E4%BB%BD%E5%A5%B6%E8%8C%B6%E8%8F%A0%E8%90%9D%E5%8C%85%23) — 40万 · 盛典
47. [范丞丞王安宇想一块去了](https://s.weibo.com/weibo?q=%23%E8%8C%83%E4%B8%9E%E4%B8%9E%E7%8E%8B%E5%AE%89%E5%AE%87%E6%83%B3%E4%B8%80%E5%9D%97%E5%8E%BB%E4%BA%86%23) — 39.9万 · 新
48. [目击者称隧道起火事故后回想十分自责](https://s.weibo.com/weibo?q=%23%E7%9B%AE%E5%87%BB%E8%80%85%E7%A7%B0%E9%9A%A7%E9%81%93%E8%B5%B7%E7%81%AB%E4%BA%8B%E6%95%85%E5%90%8E%E5%9B%9E%E6%83%B3%E5%8D%81%E5%88%86%E8%87%AA%E8%B4%A3%23) — 39.7万 · 新
49. [高速隧道内遇车辆起火如何自救](https://s.weibo.com/weibo?q=%23%E9%AB%98%E9%80%9F%E9%9A%A7%E9%81%93%E5%86%85%E9%81%87%E8%BD%A6%E8%BE%86%E8%B5%B7%E7%81%AB%E5%A6%82%E4%BD%95%E8%87%AA%E6%95%91%23) — 39.3万 · 新
50. [头等舱第一排几乎全是iPhoneDuo](https://s.weibo.com/weibo?q=%23%E5%A4%B4%E7%AD%89%E8%88%B1%E7%AC%AC%E4%B8%80%E6%8E%92%E5%87%A0%E4%B9%8E%E5%85%A8%E6%98%AFiPhoneDuo%23) — 39.1万

### 抖音

1. [沈海高速起火货车司机已被控制](https://www.douyin.com/search/%E6%B2%88%E6%B5%B7%E9%AB%98%E9%80%9F%E8%B5%B7%E7%81%AB%E8%B4%A7%E8%BD%A6%E5%8F%B8%E6%9C%BA%E5%B7%B2%E8%A2%AB%E6%8E%A7%E5%88%B6) — 1243万
2. [俄罗斯一核中心突发“严重意外”](https://www.douyin.com/search/%E4%BF%84%E7%BD%97%E6%96%AF%E4%B8%80%E6%A0%B8%E4%B8%AD%E5%BF%83%E7%AA%81%E5%8F%91%E2%80%9C%E4%B8%A5%E9%87%8D%E6%84%8F%E5%A4%96%E2%80%9D) — 1191.7万
3. [隧道内起火应该怎么办](https://www.douyin.com/search/%E9%9A%A7%E9%81%93%E5%86%85%E8%B5%B7%E7%81%AB%E5%BA%94%E8%AF%A5%E6%80%8E%E4%B9%88%E5%8A%9E) — 1188.2万
4. [吴宜泽6:2墨菲晋级四强](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD6:2%E5%A2%A8%E8%8F%B2%E6%99%8B%E7%BA%A7%E5%9B%9B%E5%BC%BA) — 1169.5万
5. [老鹰险胜76人](https://www.douyin.com/search/%E8%80%81%E9%B9%B0%E9%99%A9%E8%83%9C76%E4%BA%BA) — 1159.5万
6. [勇毅前行开新局](https://www.douyin.com/search/%E5%8B%87%E6%AF%85%E5%89%8D%E8%A1%8C%E5%BC%80%E6%96%B0%E5%B1%80) — 1158.2万
7. [美国11月非农就业数据远低于预期](https://www.douyin.com/search/%E7%BE%8E%E5%9B%BD11%E6%9C%88%E9%9D%9E%E5%86%9C%E5%B0%B1%E4%B8%9A%E6%95%B0%E6%8D%AE%E8%BF%9C%E4%BD%8E%E4%BA%8E%E9%A2%84%E6%9C%9F) — 1152.2万
8. [特斯拉FSD面向中国大陆开放](https://www.douyin.com/search/%E7%89%B9%E6%96%AF%E6%8B%89FSD%E9%9D%A2%E5%90%91%E4%B8%AD%E5%9B%BD%E5%A4%A7%E9%99%86%E5%BC%80%E6%94%BE) — 1149.4万
9. [中国电力装备提质出海](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E7%94%B5%E5%8A%9B%E8%A3%85%E5%A4%87%E6%8F%90%E8%B4%A8%E5%87%BA%E6%B5%B7) — 1101.5万
10. [阿尔山冬日不冻河奇景](https://www.douyin.com/search/%E9%98%BF%E5%B0%94%E5%B1%B1%E5%86%AC%E6%97%A5%E4%B8%8D%E5%86%BB%E6%B2%B3%E5%A5%87%E6%99%AF) — 1087万
11. [蔡天凤案3人被判终身监禁](https://www.douyin.com/search/%E8%94%A1%E5%A4%A9%E5%87%A4%E6%A1%883%E4%BA%BA%E8%A2%AB%E5%88%A4%E7%BB%88%E8%BA%AB%E7%9B%91%E7%A6%81) — 1083.9万
12. [世界最快高铁列车完成设计定型](https://www.douyin.com/search/%E4%B8%96%E7%95%8C%E6%9C%80%E5%BF%AB%E9%AB%98%E9%93%81%E5%88%97%E8%BD%A6%E5%AE%8C%E6%88%90%E8%AE%BE%E8%AE%A1%E5%AE%9A%E5%9E%8B) — 1075.5万
13. [马刺129:122胜独行侠](https://www.douyin.com/search/%E9%A9%AC%E5%88%BA129:122%E8%83%9C%E7%8B%AC%E8%A1%8C%E4%BE%A0) — 1073.6万
14. [055型导弹驱逐舰183舰抵达珠海](https://www.douyin.com/search/055%E5%9E%8B%E5%AF%BC%E5%BC%B9%E9%A9%B1%E9%80%90%E8%88%B0183%E8%88%B0%E6%8A%B5%E8%BE%BE%E7%8F%A0%E6%B5%B7) — 1025.7万
15. [金铲铲棱彩音乐盛典阵容攻略](https://www.douyin.com/search/%E9%87%91%E9%93%B2%E9%93%B2%E6%A3%B1%E5%BD%A9%E9%9F%B3%E4%B9%90%E7%9B%9B%E5%85%B8%E9%98%B5%E5%AE%B9%E6%94%BB%E7%95%A5) — 1019.8万
16. [最强厄尔尼诺预计持续至明年3月](https://www.douyin.com/search/%E6%9C%80%E5%BC%BA%E5%8E%84%E5%B0%94%E5%B0%BC%E8%AF%BA%E9%A2%84%E8%AE%A1%E6%8C%81%E7%BB%AD%E8%87%B3%E6%98%8E%E5%B9%B43%E6%9C%88) — 962.2万
17. [当我2026年还坚持古早审美](https://www.douyin.com/search/%E5%BD%93%E6%88%912026%E5%B9%B4%E8%BF%98%E5%9D%9A%E6%8C%81%E5%8F%A4%E6%97%A9%E5%AE%A1%E7%BE%8E) — 923.1万
18. [紫荆花盛开乐器合奏挑战](https://www.douyin.com/search/%E7%B4%AB%E8%8D%86%E8%8A%B1%E7%9B%9B%E5%BC%80%E4%B9%90%E5%99%A8%E5%90%88%E5%A5%8F%E6%8C%91%E6%88%98) — 917.2万
19. [德国外长瓦德富尔将访华](https://www.douyin.com/search/%E5%BE%B7%E5%9B%BD%E5%A4%96%E9%95%BF%E7%93%A6%E5%BE%B7%E5%AF%8C%E5%B0%94%E5%B0%86%E8%AE%BF%E5%8D%8E) — 911.1万
20. [湘超决赛长沙vs湘潭](https://www.douyin.com/search/%E6%B9%98%E8%B6%85%E5%86%B3%E8%B5%9B%E9%95%BF%E6%B2%99vs%E6%B9%98%E6%BD%AD) — 910.8万
21. [波兰总理图斯克将访华](https://www.douyin.com/search/%E6%B3%A2%E5%85%B0%E6%80%BB%E7%90%86%E5%9B%BE%E6%96%AF%E5%85%8B%E5%B0%86%E8%AE%BF%E5%8D%8E) — 910.7万
22. [抖音商城双12省心好券来了](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E5%95%86%E5%9F%8E%E5%8F%8C12%E7%9C%81%E5%BF%83%E5%A5%BD%E5%88%B8%E6%9D%A5%E4%BA%86) — 907.5万
23. [特斯拉FSD国内落地车主怎么看](https://www.douyin.com/search/%E7%89%B9%E6%96%AF%E6%8B%89FSD%E5%9B%BD%E5%86%85%E8%90%BD%E5%9C%B0%E8%BD%A6%E4%B8%BB%E6%80%8E%E4%B9%88%E7%9C%8B) — 905.2万
24. [原神7.3版本前瞻](https://www.douyin.com/search/%E5%8E%9F%E7%A5%9E7.3%E7%89%88%E6%9C%AC%E5%89%8D%E7%9E%BB) — 904.5万
25. [北京双休日雨雪轮番上阵](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E5%8F%8C%E4%BC%91%E6%97%A5%E9%9B%A8%E9%9B%AA%E8%BD%AE%E7%95%AA%E4%B8%8A%E9%98%B5) — 904万
26. [星布谷地正式上线](https://www.douyin.com/search/%E6%98%9F%E5%B8%83%E8%B0%B7%E5%9C%B0%E6%AD%A3%E5%BC%8F%E4%B8%8A%E7%BA%BF) — 899.4万
27. [黄仁勋听证会上多次称我不记得](https://www.douyin.com/search/%E9%BB%84%E4%BB%81%E5%8B%8B%E5%90%AC%E8%AF%81%E4%BC%9A%E4%B8%8A%E5%A4%9A%E6%AC%A1%E7%A7%B0%E6%88%91%E4%B8%8D%E8%AE%B0%E5%BE%97) — 886.3万
28. [水母烟花一放过年氛围就来了](https://www.douyin.com/search/%E6%B0%B4%E6%AF%8D%E7%83%9F%E8%8A%B1%E4%B8%80%E6%94%BE%E8%BF%87%E5%B9%B4%E6%B0%9B%E5%9B%B4%E5%B0%B1%E6%9D%A5%E4%BA%86) — 873.7万
29. [刘冲就VOGUE编辑挂人事件道歉](https://www.douyin.com/search/%E5%88%98%E5%86%B2%E5%B0%B1VOGUE%E7%BC%96%E8%BE%91%E6%8C%82%E4%BA%BA%E4%BA%8B%E4%BB%B6%E9%81%93%E6%AD%89) — 873.5万
30. [2026年热梗班报名啦](https://www.douyin.com/search/2026%E5%B9%B4%E7%83%AD%E6%A2%97%E7%8F%AD%E6%8A%A5%E5%90%8D%E5%95%A6) — 864.7万
31. [叮铃铃一响硬照出场](https://www.douyin.com/search/%E5%8F%AE%E9%93%83%E9%93%83%E4%B8%80%E5%93%8D%E7%A1%AC%E7%85%A7%E5%87%BA%E5%9C%BA) — 863.4万
32. [河北邢台市宁晋县发生2.6级地震](https://www.douyin.com/search/%E6%B2%B3%E5%8C%97%E9%82%A2%E5%8F%B0%E5%B8%82%E5%AE%81%E6%99%8B%E5%8E%BF%E5%8F%91%E7%94%9F2.6%E7%BA%A7%E5%9C%B0%E9%9C%87) — 861万
33. [座山雕才是中性风穿搭的神](https://www.douyin.com/search/%E5%BA%A7%E5%B1%B1%E9%9B%95%E6%89%8D%E6%98%AF%E4%B8%AD%E6%80%A7%E9%A3%8E%E7%A9%BF%E6%90%AD%E7%9A%84%E7%A5%9E) — 844.3万
34. [女弟子峨眉落地签神图有了](https://www.douyin.com/search/%E5%A5%B3%E5%BC%9F%E5%AD%90%E5%B3%A8%E7%9C%89%E8%90%BD%E5%9C%B0%E7%AD%BE%E7%A5%9E%E5%9B%BE%E6%9C%89%E4%BA%86) — 823万
35. [没天赋的我也在开花](https://www.douyin.com/search/%E6%B2%A1%E5%A4%A9%E8%B5%8B%E7%9A%84%E6%88%91%E4%B9%9F%E5%9C%A8%E5%BC%80%E8%8A%B1) — 813.2万
36. [赛考斯入驻抖音](https://www.douyin.com/search/%E8%B5%9B%E8%80%83%E6%96%AF%E5%85%A5%E9%A9%BB%E6%8A%96%E9%9F%B3) — 808万
37. [王力宏温州演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%8A%9B%E5%AE%8F%E6%B8%A9%E5%B7%9E%E6%BC%94%E5%94%B1%E4%BC%9A) — 797.3万
38. [熬过星期五生龙又活虎](https://www.douyin.com/search/%E7%86%AC%E8%BF%87%E6%98%9F%E6%9C%9F%E4%BA%94%E7%94%9F%E9%BE%99%E5%8F%88%E6%B4%BB%E8%99%8E) — 790.4万
39. [石宇奇羽超联赛复出开门红](https://www.douyin.com/search/%E7%9F%B3%E5%AE%87%E5%A5%87%E7%BE%BD%E8%B6%85%E8%81%94%E8%B5%9B%E5%A4%8D%E5%87%BA%E5%BC%80%E9%97%A8%E7%BA%A2) — 783.9万
40. [冷脸萌世伊摇挑战](https://www.douyin.com/search/%E5%86%B7%E8%84%B8%E8%90%8C%E4%B8%96%E4%BC%8A%E6%91%87%E6%8C%91%E6%88%98) — 780.8万
41. [声生不息第三期舞台](https://www.douyin.com/search/%E5%A3%B0%E7%94%9F%E4%B8%8D%E6%81%AF%E7%AC%AC%E4%B8%89%E6%9C%9F%E8%88%9E%E5%8F%B0) — 779.7万
42. [星布谷地开服攻略](https://www.douyin.com/search/%E6%98%9F%E5%B8%83%E8%B0%B7%E5%9C%B0%E5%BC%80%E6%9C%8D%E6%94%BB%E7%95%A5) — 779万
43. [魏子宸帅哥扭腰](https://www.douyin.com/search/%E9%AD%8F%E5%AD%90%E5%AE%B8%E5%B8%85%E5%93%A5%E6%89%AD%E8%85%B0) — 778.7万
44. [复仇者联盟5预售开启](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E9%A2%84%E5%94%AE%E5%BC%80%E5%90%AF) — 776.8万
45. [寻找我的跨年搭子](https://www.douyin.com/search/%E5%AF%BB%E6%89%BE%E6%88%91%E7%9A%84%E8%B7%A8%E5%B9%B4%E6%90%AD%E5%AD%90) — 776.2万
46. [螃蟹舞手势舞挑战](https://www.douyin.com/search/%E8%9E%83%E8%9F%B9%E8%88%9E%E6%89%8B%E5%8A%BF%E8%88%9E%E6%8C%91%E6%88%98) — 775.9万
47. [百分大战打到CF胜利广场了](https://www.douyin.com/search/%E7%99%BE%E5%88%86%E5%A4%A7%E6%88%98%E6%89%93%E5%88%B0CF%E8%83%9C%E5%88%A9%E5%B9%BF%E5%9C%BA%E4%BA%86) — 775.7万
48. [给给给苹果糖添麻烦了](https://www.douyin.com/search/%E7%BB%99%E7%BB%99%E7%BB%99%E8%8B%B9%E6%9E%9C%E7%B3%96%E6%B7%BB%E9%BA%BB%E7%83%A6%E4%BA%86) — 775.3万
49. [也是看到小鸡跳团舞了](https://www.douyin.com/search/%E4%B9%9F%E6%98%AF%E7%9C%8B%E5%88%B0%E5%B0%8F%E9%B8%A1%E8%B7%B3%E5%9B%A2%E8%88%9E%E4%BA%86) — 775万
50. [一汽大众宝来停产停售](https://www.douyin.com/search/%E4%B8%80%E6%B1%BD%E5%A4%A7%E4%BC%97%E5%AE%9D%E6%9D%A5%E5%81%9C%E4%BA%A7%E5%81%9C%E5%94%AE) — 774.8万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-05.md)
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
