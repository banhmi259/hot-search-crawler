# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-20 01:56**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [白小纯输了](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E8%BE%93%E4%BA%86) — 88.6万 · 热
2. [好声音学员伍佳丽离世](https://s.weibo.com/weibo?q=%23%E5%A5%BD%E5%A3%B0%E9%9F%B3%E5%AD%A6%E5%91%98%E4%BC%8D%E4%BD%B3%E4%B8%BD%E7%A6%BB%E4%B8%96%23) — 51.6万 · 热
3. [中央农村工作会议三大信号](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%A4%AE%E5%86%9C%E6%9D%91%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%E4%B8%89%E5%A4%A7%E4%BF%A1%E5%8F%B7%23) — 43.3万
4. [日本上空出现大量乌鸦宛如末日景象](https://s.weibo.com/weibo?q=%23%E6%97%A5%E6%9C%AC%E4%B8%8A%E7%A9%BA%E5%87%BA%E7%8E%B0%E5%A4%A7%E9%87%8F%E4%B9%8C%E9%B8%A6%E5%AE%9B%E5%A6%82%E6%9C%AB%E6%97%A5%E6%99%AF%E8%B1%A1%23) — 42万 · 热
5. [特朗普称中国台湾让台当局气急败坏](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E7%A7%B0%E4%B8%AD%E5%9B%BD%E5%8F%B0%E6%B9%BE%E8%AE%A9%E5%8F%B0%E5%BD%93%E5%B1%80%E6%B0%94%E6%80%A5%E8%B4%A5%E5%9D%8F%23) — 39.8万 · 热
6. [唐艺昕瘦成这样了礼服还勒](https://s.weibo.com/weibo?q=%E5%94%90%E8%89%BA%E6%98%95%E7%98%A6%E6%88%90%E8%BF%99%E6%A0%B7%E4%BA%86%E7%A4%BC%E6%9C%8D%E8%BF%98%E5%8B%92) — 38万 · 热
7. [兰香如故一晚拿了8个奖](https://s.weibo.com/weibo?q=%23%E5%85%B0%E9%A6%99%E5%A6%82%E6%95%85%E4%B8%80%E6%99%9A%E6%8B%BF%E4%BA%868%E4%B8%AA%E5%A5%96%23) — 31.2万 · 盛典
8. [笔记本电脑价格涨疯了商家愁死了](https://s.weibo.com/weibo?q=%23%E7%AC%94%E8%AE%B0%E6%9C%AC%E7%94%B5%E8%84%91%E4%BB%B7%E6%A0%BC%E6%B6%A8%E7%96%AF%E4%BA%86%E5%95%86%E5%AE%B6%E6%84%81%E6%AD%BB%E4%BA%86%23) — 28.3万
9. [金鹅荣誉没有尚公主](https://s.weibo.com/weibo?q=%23%E9%87%91%E9%B9%85%E8%8D%A3%E8%AA%89%E6%B2%A1%E6%9C%89%E5%B0%9A%E5%85%AC%E4%B8%BB%23) — 20.9万
10. [奶奶床上铺了32层床单](https://s.weibo.com/weibo?q=%E5%A5%B6%E5%A5%B6%E5%BA%8A%E4%B8%8A%E9%93%BA%E4%BA%8632%E5%B1%82%E5%BA%8A%E5%8D%95) — 20.2万
11. [脑瘫女孩被帅小伙倒追已结婚怀孕](https://s.weibo.com/weibo?q=%23%E8%84%91%E7%98%AB%E5%A5%B3%E5%AD%A9%E8%A2%AB%E5%B8%85%E5%B0%8F%E4%BC%99%E5%80%92%E8%BF%BD%E5%B7%B2%E7%BB%93%E5%A9%9A%E6%80%80%E5%AD%95%23) — 18.9万 · 新
12. [玛莎拉蒂跌破35万元](https://s.weibo.com/weibo?q=%23%E7%8E%9B%E8%8E%8E%E6%8B%89%E8%92%82%E8%B7%8C%E7%A0%B435%E4%B8%87%E5%85%83%23) — 18.4万
13. [领域说和青稚单挑被打到手抖](https://s.weibo.com/weibo?q=%23%E9%A2%86%E5%9F%9F%E8%AF%B4%E5%92%8C%E9%9D%92%E7%A8%9A%E5%8D%95%E6%8C%91%E8%A2%AB%E6%89%93%E5%88%B0%E6%89%8B%E6%8A%96%23) — 17.5万
14. [檀健次卢昱晓雪中共舞](https://s.weibo.com/weibo?q=%23%E6%AA%80%E5%81%A5%E6%AC%A1%E5%8D%A2%E6%98%B1%E6%99%93%E9%9B%AA%E4%B8%AD%E5%85%B1%E8%88%9E%23) — 16.7万
15. [白小纯直播](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%9B%B4%E6%92%AD) — 15.5万
16. [陈钰琪怀孕风波后首次活动状态](https://s.weibo.com/weibo?q=%23%E9%99%88%E9%92%B0%E7%90%AA%E6%80%80%E5%AD%95%E9%A3%8E%E6%B3%A2%E5%90%8E%E9%A6%96%E6%AC%A1%E6%B4%BB%E5%8A%A8%E7%8A%B6%E6%80%81%23) — 15万
17. [刘思慕第一次参加漫威晚宴没人理](https://s.weibo.com/weibo?q=%23%E5%88%98%E6%80%9D%E6%85%95%E7%AC%AC%E4%B8%80%E6%AC%A1%E5%8F%82%E5%8A%A0%E6%BC%AB%E5%A8%81%E6%99%9A%E5%AE%B4%E6%B2%A1%E4%BA%BA%E7%90%86%23) — 14.4万
18. [花花输给青稚的原因](https://s.weibo.com/weibo?q=%23%E8%8A%B1%E8%8A%B1%E8%BE%93%E7%BB%99%E9%9D%92%E7%A8%9A%E7%9A%84%E5%8E%9F%E5%9B%A0%23) — 13.2万
19. [骄阳似我](https://s.weibo.com/weibo?q=%E9%AA%84%E9%98%B3%E4%BC%BC%E6%88%91) — 12.3万 · 盛典
20. [章莹颖男友讲述遗体搜寻受阻原因](https://s.weibo.com/weibo?q=%23%E7%AB%A0%E8%8E%B9%E9%A2%96%E7%94%B7%E5%8F%8B%E8%AE%B2%E8%BF%B0%E9%81%97%E4%BD%93%E6%90%9C%E5%AF%BB%E5%8F%97%E9%98%BB%E5%8E%9F%E5%9B%A0%23) — 12万
21. [星星人跟羊有啥关系](https://s.weibo.com/weibo?q=%E6%98%9F%E6%98%9F%E4%BA%BA%E8%B7%9F%E7%BE%8A%E6%9C%89%E5%95%A5%E5%85%B3%E7%B3%BB) — 11.9万 · 新
22. [白日提灯](https://s.weibo.com/weibo?q=%E7%99%BD%E6%97%A5%E6%8F%90%E7%81%AF) — 11.9万 · 新
23. [倒车10分钟被奔驰男求加微信](https://s.weibo.com/weibo?q=%E5%80%92%E8%BD%A610%E5%88%86%E9%92%9F%E8%A2%AB%E5%A5%94%E9%A9%B0%E7%94%B7%E6%B1%82%E5%8A%A0%E5%BE%AE%E4%BF%A1) — 11.8万
24. [男朋友说一上来就索取很反感](https://s.weibo.com/weibo?q=%E7%94%B7%E6%9C%8B%E5%8F%8B%E8%AF%B4%E4%B8%80%E4%B8%8A%E6%9D%A5%E5%B0%B1%E7%B4%A2%E5%8F%96%E5%BE%88%E5%8F%8D%E6%84%9F) — 11.7万
25. [金饰克价年内已暴跌超600元](https://s.weibo.com/weibo?q=%23%E9%87%91%E9%A5%B0%E5%85%8B%E4%BB%B7%E5%B9%B4%E5%86%85%E5%B7%B2%E6%9A%B4%E8%B7%8C%E8%B6%85600%E5%85%83%23) — 11.7万
26. [王楚然丞磊否认恋情](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E7%84%B6%E4%B8%9E%E7%A3%8A%E5%90%A6%E8%AE%A4%E6%81%8B%E6%83%85) — 11.3万
27. [白鹿陈哲远朝玉阶横店下雪玄学](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E9%99%88%E5%93%B2%E8%BF%9C%E6%9C%9D%E7%8E%89%E9%98%B6%E6%A8%AA%E5%BA%97%E4%B8%8B%E9%9B%AA%E7%8E%84%E5%AD%A6%23) — 10.8万 · 剧集
28. [女子爬山意外找到去世发小坟墓](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E7%88%AC%E5%B1%B1%E6%84%8F%E5%A4%96%E6%89%BE%E5%88%B0%E5%8E%BB%E4%B8%96%E5%8F%91%E5%B0%8F%E5%9D%9F%E5%A2%93%23) — 10.6万 · 新
29. [特朗普说不卖给中国芯片相当荒唐](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E8%AF%B4%E4%B8%8D%E5%8D%96%E7%BB%99%E4%B8%AD%E5%9B%BD%E8%8A%AF%E7%89%87%E7%9B%B8%E5%BD%93%E8%8D%92%E5%94%90%23) — 10.2万
30. [周杰伦晴天5700万却排第三](https://s.weibo.com/weibo?q=%E5%91%A8%E6%9D%B0%E4%BC%A6%E6%99%B4%E5%A4%A95700%E4%B8%87%E5%8D%B4%E6%8E%92%E7%AC%AC%E4%B8%89) — 9.3万 · 音乐
31. [墨宝非宝说十二年故人戏没卖版权](https://s.weibo.com/weibo?q=%23%E5%A2%A8%E5%AE%9D%E9%9D%9E%E5%AE%9D%E8%AF%B4%E5%8D%81%E4%BA%8C%E5%B9%B4%E6%95%85%E4%BA%BA%E6%88%8F%E6%B2%A1%E5%8D%96%E7%89%88%E6%9D%83%23) — 9.3万 · 新
32. [朱珠私宴邀请了刘冲李现刘亦菲杨天真](https://s.weibo.com/weibo?q=%23%E6%9C%B1%E7%8F%A0%E7%A7%81%E5%AE%B4%E9%82%80%E8%AF%B7%E4%BA%86%E5%88%98%E5%86%B2%E6%9D%8E%E7%8E%B0%E5%88%98%E4%BA%A6%E8%8F%B2%E6%9D%A8%E5%A4%A9%E7%9C%9F%23) — 9.2万
33. [吴青峰怎么了](https://s.weibo.com/weibo?q=%E5%90%B4%E9%9D%92%E5%B3%B0%E6%80%8E%E4%B9%88%E4%BA%86) — 9.2万
34. [宋亚轩刘耀文又去滑雪了](https://s.weibo.com/weibo?q=%23%E5%AE%8B%E4%BA%9A%E8%BD%A9%E5%88%98%E8%80%80%E6%96%87%E5%8F%88%E5%8E%BB%E6%BB%91%E9%9B%AA%E4%BA%86%23) — 8.9万
35. [蔚来et5t](https://s.weibo.com/weibo?q=%E8%94%9A%E6%9D%A5et5t) — 8.4万
36. [监控AI思考只剩3到12个月](https://s.weibo.com/weibo?q=%E7%9B%91%E6%8E%A7AI%E6%80%9D%E8%80%83%E5%8F%AA%E5%89%A93%E5%88%B012%E4%B8%AA%E6%9C%88) — 8.3万
37. [小孩读书真的不需要管吗](https://s.weibo.com/weibo?q=%E5%B0%8F%E5%AD%A9%E8%AF%BB%E4%B9%A6%E7%9C%9F%E7%9A%84%E4%B8%8D%E9%9C%80%E8%A6%81%E7%AE%A1%E5%90%97) — 8.1万
38. [王菲几乎零宣发拿下年度卓越歌手](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E8%8F%B2%E5%87%A0%E4%B9%8E%E9%9B%B6%E5%AE%A3%E5%8F%91%E6%8B%BF%E4%B8%8B%E5%B9%B4%E5%BA%A6%E5%8D%93%E8%B6%8A%E6%AD%8C%E6%89%8B%23) — 7.8万 · 音乐
39. [李勒优忙活一上午没饭吃](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E5%8B%92%E4%BC%98%E5%BF%99%E6%B4%BB%E4%B8%80%E4%B8%8A%E5%8D%88%E6%B2%A1%E9%A5%AD%E5%90%83%23) — 7.8万
40. [南方暴雪大暴雪又来了](https://s.weibo.com/weibo?q=%23%E5%8D%97%E6%96%B9%E6%9A%B4%E9%9B%AA%E5%A4%A7%E6%9A%B4%E9%9B%AA%E5%8F%88%E6%9D%A5%E4%BA%86%23) — 7.3万
41. [PEL刺激杯单挑王8强](https://s.weibo.com/weibo?q=%23PEL%E5%88%BA%E6%BF%80%E6%9D%AF%E5%8D%95%E6%8C%91%E7%8E%8B8%E5%BC%BA%23) — 7.2万
42. [腾讯今年四部赚钱大剧](https://s.weibo.com/weibo?q=%23%E8%85%BE%E8%AE%AF%E4%BB%8A%E5%B9%B4%E5%9B%9B%E9%83%A8%E8%B5%9A%E9%92%B1%E5%A4%A7%E5%89%A7%23) — 7.2万 · 盛典
43. [中国博主伦敦遭种族歧视辱骂](https://s.weibo.com/weibo?q=%E4%B8%AD%E5%9B%BD%E5%8D%9A%E4%B8%BB%E4%BC%A6%E6%95%A6%E9%81%AD%E7%A7%8D%E6%97%8F%E6%AD%A7%E8%A7%86%E8%BE%B1%E9%AA%82) — 7.2万
44. [虞书欣脱皮衣那一下](https://s.weibo.com/weibo?q=%23%E8%99%9E%E4%B9%A6%E6%AC%A3%E8%84%B1%E7%9A%AE%E8%A1%A3%E9%82%A3%E4%B8%80%E4%B8%8B%23) — 7.1万 · 演出
45. [朱志鑫梓渝肖战星光人物TOP3](https://s.weibo.com/weibo?q=%23%E6%9C%B1%E5%BF%97%E9%91%AB%E6%A2%93%E6%B8%9D%E8%82%96%E6%88%98%E6%98%9F%E5%85%89%E4%BA%BA%E7%89%A9TOP3%23) — 6.9万
46. [梁朝伟去看刘德华演唱会](https://s.weibo.com/weibo?q=%23%E6%A2%81%E6%9C%9D%E4%BC%9F%E5%8E%BB%E7%9C%8B%E5%88%98%E5%BE%B7%E5%8D%8E%E6%BC%94%E5%94%B1%E4%BC%9A%23) — 6.6万 · 演出
47. [石宇奇首局4比21机器人](https://s.weibo.com/weibo?q=%E7%9F%B3%E5%AE%87%E5%A5%87%E9%A6%96%E5%B1%804%E6%AF%9421%E6%9C%BA%E5%99%A8%E4%BA%BA) — 6.4万
48. [单挑王](https://s.weibo.com/weibo?q=%E5%8D%95%E6%8C%91%E7%8E%8B) — 6.4万
49. [虞书欣舞台直接丢掉帽子](https://s.weibo.com/weibo?q=%23%E8%99%9E%E4%B9%A6%E6%AC%A3%E8%88%9E%E5%8F%B0%E7%9B%B4%E6%8E%A5%E4%B8%A2%E6%8E%89%E5%B8%BD%E5%AD%90%23) — 6.4万 · 新
50. [男婴身亡涉事母亲怀孕被监视居住](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%A9%B4%E8%BA%AB%E4%BA%A1%E6%B6%89%E4%BA%8B%E6%AF%8D%E4%BA%B2%E6%80%80%E5%AD%95%E8%A2%AB%E7%9B%91%E8%A7%86%E5%B1%85%E4%BD%8F%23) — 6.4万

### 抖音

1. [AQ击败UR晋级启点赛](https://www.douyin.com/search/AQ%E5%87%BB%E8%B4%A5UR%E6%99%8B%E7%BA%A7%E5%90%AF%E7%82%B9%E8%B5%9B) — 1232.8万
2. [2027考研开考](https://www.douyin.com/search/2027%E8%80%83%E7%A0%94%E5%BC%80%E8%80%83) — 1204.4万
3. [农业强链激发乡村新活力](https://www.douyin.com/search/%E5%86%9C%E4%B8%9A%E5%BC%BA%E9%93%BE%E6%BF%80%E5%8F%91%E4%B9%A1%E6%9D%91%E6%96%B0%E6%B4%BB%E5%8A%9B) — 1152.3万
4. [不小心拍出了人生街拍](https://www.douyin.com/search/%E4%B8%8D%E5%B0%8F%E5%BF%83%E6%8B%8D%E5%87%BA%E4%BA%86%E4%BA%BA%E7%94%9F%E8%A1%97%E6%8B%8D) — 1127.2万
5. [抖音非遗年终大赏来了](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E9%9D%9E%E9%81%97%E5%B9%B4%E7%BB%88%E5%A4%A7%E8%B5%8F%E6%9D%A5%E4%BA%86) — 1050.8万
6. [有缘无份这结局我认](https://www.douyin.com/search/%E6%9C%89%E7%BC%98%E6%97%A0%E4%BB%BD%E8%BF%99%E7%BB%93%E5%B1%80%E6%88%91%E8%AE%A4) — 1050.1万
7. [西湖初雪美成古风壁纸](https://www.douyin.com/search/%E8%A5%BF%E6%B9%96%E5%88%9D%E9%9B%AA%E7%BE%8E%E6%88%90%E5%8F%A4%E9%A3%8E%E5%A3%81%E7%BA%B8) — 938.9万
8. [剑出鞘恩怨了谁笑](https://www.douyin.com/search/%E5%89%91%E5%87%BA%E9%9E%98%E6%81%A9%E6%80%A8%E4%BA%86%E8%B0%81%E7%AC%91) — 921.3万
9. [永劫无间凡人修仙传联动](https://www.douyin.com/search/%E6%B0%B8%E5%8A%AB%E6%97%A0%E9%97%B4%E5%87%A1%E4%BA%BA%E4%BF%AE%E4%BB%99%E4%BC%A0%E8%81%94%E5%8A%A8) — 918.4万
10. [2026最值得打卡的机位](https://www.douyin.com/search/2026%E6%9C%80%E5%80%BC%E5%BE%97%E6%89%93%E5%8D%A1%E7%9A%84%E6%9C%BA%E4%BD%8D) — 918万
11. [这届网友开始自己手搓春晚短片](https://www.douyin.com/search/%E8%BF%99%E5%B1%8A%E7%BD%91%E5%8F%8B%E5%BC%80%E5%A7%8B%E8%87%AA%E5%B7%B1%E6%89%8B%E6%90%93%E6%98%A5%E6%99%9A%E7%9F%AD%E7%89%87) — 917.6万
12. [特朗普警告韩国不给钱就撤军](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E8%AD%A6%E5%91%8A%E9%9F%A9%E5%9B%BD%E4%B8%8D%E7%BB%99%E9%92%B1%E5%B0%B1%E6%92%A4%E5%86%9B) — 917.3万
13. [热敏纸经常摸会致癌吗](https://www.douyin.com/search/%E7%83%AD%E6%95%8F%E7%BA%B8%E7%BB%8F%E5%B8%B8%E6%91%B8%E4%BC%9A%E8%87%B4%E7%99%8C%E5%90%97) — 914.8万
14. [徐杰23分率广东胜北京控股](https://www.douyin.com/search/%E5%BE%90%E6%9D%B023%E5%88%86%E7%8E%87%E5%B9%BF%E4%B8%9C%E8%83%9C%E5%8C%97%E4%BA%AC%E6%8E%A7%E8%82%A1) — 914.4万
15. [复联5细节越扒越有](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E7%BB%86%E8%8A%82%E8%B6%8A%E6%89%92%E8%B6%8A%E6%9C%89) — 912.6万
16. [当你的发丝微乱有阵风吹过](https://www.douyin.com/search/%E5%BD%93%E4%BD%A0%E7%9A%84%E5%8F%91%E4%B8%9D%E5%BE%AE%E4%B9%B1%E6%9C%89%E9%98%B5%E9%A3%8E%E5%90%B9%E8%BF%87) — 911万
17. [新年将至手势舞](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E5%B0%86%E8%87%B3%E6%89%8B%E5%8A%BF%E8%88%9E) — 906.8万
18. [刘德华香港演唱会直拍](https://www.douyin.com/search/%E5%88%98%E5%BE%B7%E5%8D%8E%E9%A6%99%E6%B8%AF%E6%BC%94%E5%94%B1%E4%BC%9A%E7%9B%B4%E6%8B%8D) — 906.5万
19. [王嘉尔合肥演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E5%90%88%E8%82%A5%E6%BC%94%E5%94%B1%E4%BC%9A) — 904.2万
20. [Yagami加冕劫杯单排总冠军](https://www.douyin.com/search/Yagami%E5%8A%A0%E5%86%95%E5%8A%AB%E6%9D%AF%E5%8D%95%E6%8E%92%E6%80%BB%E5%86%A0%E5%86%9B) — 882.6万
21. [考研英语](https://www.douyin.com/search/%E8%80%83%E7%A0%94%E8%8B%B1%E8%AF%AD) — 879.8万
22. [哈兰德丁俊晖吴宜泽同框合影](https://www.douyin.com/search/%E5%93%88%E5%85%B0%E5%BE%B7%E4%B8%81%E4%BF%8A%E6%99%96%E5%90%B4%E5%AE%9C%E6%B3%BD%E5%90%8C%E6%A1%86%E5%90%88%E5%BD%B1) — 878.3万
23. [心诉观后感](https://www.douyin.com/search/%E5%BF%83%E8%AF%89%E8%A7%82%E5%90%8E%E6%84%9F) — 856.5万
24. [同曦董事长质疑CBA裁判判罚](https://www.douyin.com/search/%E5%90%8C%E6%9B%A6%E8%91%A3%E4%BA%8B%E9%95%BF%E8%B4%A8%E7%96%91CBA%E8%A3%81%E5%88%A4%E5%88%A4%E7%BD%9A) — 847.4万
25. [周杰伦三亚演唱会](https://www.douyin.com/search/%E5%91%A8%E6%9D%B0%E4%BC%A6%E4%B8%89%E4%BA%9A%E6%BC%94%E5%94%B1%E4%BC%9A) — 844.5万
26. [小个子的跨年穿搭](https://www.douyin.com/search/%E5%B0%8F%E4%B8%AA%E5%AD%90%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) — 841.4万
27. [周末熟人见面不咕嘟](https://www.douyin.com/search/%E5%91%A8%E6%9C%AB%E7%86%9F%E4%BA%BA%E8%A7%81%E9%9D%A2%E4%B8%8D%E5%92%95%E5%98%9F) — 837.6万
28. [雪花多舍不得冬天](https://www.douyin.com/search/%E9%9B%AA%E8%8A%B1%E5%A4%9A%E8%88%8D%E4%B8%8D%E5%BE%97%E5%86%AC%E5%A4%A9) — 834万
29. [檀健次看长沙初雪](https://www.douyin.com/search/%E6%AA%80%E5%81%A5%E6%AC%A1%E7%9C%8B%E9%95%BF%E6%B2%99%E5%88%9D%E9%9B%AA) — 820.9万
30. [冷都女的衣橱不止黑色](https://www.douyin.com/search/%E5%86%B7%E9%83%BD%E5%A5%B3%E7%9A%84%E8%A1%A3%E6%A9%B1%E4%B8%8D%E6%AD%A2%E9%BB%91%E8%89%B2) — 820.4万
31. [火影手游coke杯官宣](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E6%89%8B%E6%B8%B8coke%E6%9D%AF%E5%AE%98%E5%AE%A3) — 816.5万
32. [复联5结尾最后一分钟好震撼](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E7%BB%93%E5%B0%BE%E6%9C%80%E5%90%8E%E4%B8%80%E5%88%86%E9%92%9F%E5%A5%BD%E9%9C%87%E6%92%BC) — 811.7万
33. [单依纯北京演唱会](https://www.douyin.com/search/%E5%8D%95%E4%BE%9D%E7%BA%AF%E5%8C%97%E4%BA%AC%E6%BC%94%E5%94%B1%E4%BC%9A) — 796.6万
34. [虞书欣上海场造型大赏](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%B8%8A%E6%B5%B7%E5%9C%BA%E9%80%A0%E5%9E%8B%E5%A4%A7%E8%B5%8F) — 789.3万
35. [喜人奇妙夜3第二期repo](https://www.douyin.com/search/%E5%96%9C%E4%BA%BA%E5%A5%87%E5%A6%99%E5%A4%9C3%E7%AC%AC%E4%BA%8C%E6%9C%9Frepo) — 782.8万
36. [雪中悍刀行动画世子归来](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E4%B8%96%E5%AD%90%E5%BD%92%E6%9D%A5) — 782.3万
37. [晒出葡萄成熟时](https://www.douyin.com/search/%E6%99%92%E5%87%BA%E8%91%A1%E8%90%84%E6%88%90%E7%86%9F%E6%97%B6) — 781.1万
38. [全网沦陷雪中悍刀行](https://www.douyin.com/search/%E5%85%A8%E7%BD%91%E6%B2%A6%E9%99%B7%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C) — 776.3万
39. [武动乾坤林动绝境反杀](https://www.douyin.com/search/%E6%AD%A6%E5%8A%A8%E4%B9%BE%E5%9D%A4%E6%9E%97%E5%8A%A8%E7%BB%9D%E5%A2%83%E5%8F%8D%E6%9D%80) — 775.7万
40. [今年考研政治难吗](https://www.douyin.com/search/%E4%BB%8A%E5%B9%B4%E8%80%83%E7%A0%94%E6%94%BF%E6%B2%BB%E9%9A%BE%E5%90%97) — 774.6万
41. [烽火夸雪中动画做得好](https://www.douyin.com/search/%E7%83%BD%E7%81%AB%E5%A4%B8%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E5%81%9A%E5%BE%97%E5%A5%BD) — 773.8万
42. [王鹤棣回应自己身上最离谱的新闻](https://www.douyin.com/search/%E7%8E%8B%E9%B9%A4%E6%A3%A3%E5%9B%9E%E5%BA%94%E8%87%AA%E5%B7%B1%E8%BA%AB%E4%B8%8A%E6%9C%80%E7%A6%BB%E8%B0%B1%E7%9A%84%E6%96%B0%E9%97%BB) — 773.6万
43. [雪中徐家军全员硬骨头](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E5%BE%90%E5%AE%B6%E5%86%9B%E5%85%A8%E5%91%98%E7%A1%AC%E9%AA%A8%E5%A4%B4) — 773.6万
44. [恭喜老己拿到大奖状了](https://www.douyin.com/search/%E6%81%AD%E5%96%9C%E8%80%81%E5%B7%B1%E6%8B%BF%E5%88%B0%E5%A4%A7%E5%A5%96%E7%8A%B6%E4%BA%86) — 773.3万
45. [抖音画师集体请客吃粮](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E7%94%BB%E5%B8%88%E9%9B%86%E4%BD%93%E8%AF%B7%E5%AE%A2%E5%90%83%E7%B2%AE) — 772.7万
46. [小姨牌噜噜鞋太可爱了叭](https://www.douyin.com/search/%E5%B0%8F%E5%A7%A8%E7%89%8C%E5%99%9C%E5%99%9C%E9%9E%8B%E5%A4%AA%E5%8F%AF%E7%88%B1%E4%BA%86%E5%8F%AD) — 772.6万
47. [冬日淡色猫眼美甲太温柔](https://www.douyin.com/search/%E5%86%AC%E6%97%A5%E6%B7%A1%E8%89%B2%E7%8C%AB%E7%9C%BC%E7%BE%8E%E7%94%B2%E5%A4%AA%E6%B8%A9%E6%9F%94) — 772.5万
48. [JCK双冠军之夜开战](https://www.douyin.com/search/JCK%E5%8F%8C%E5%86%A0%E5%86%9B%E4%B9%8B%E5%A4%9C%E5%BC%80%E6%88%98) — 772.2万
49. [范丞丞申请成为你的专属欧巴](https://www.douyin.com/search/%E8%8C%83%E4%B8%9E%E4%B8%9E%E7%94%B3%E8%AF%B7%E6%88%90%E4%B8%BA%E4%BD%A0%E7%9A%84%E4%B8%93%E5%B1%9E%E6%AC%A7%E5%B7%B4) — 771万
50. [吃货界有自己的年度大考](https://www.douyin.com/search/%E5%90%83%E8%B4%A7%E7%95%8C%E6%9C%89%E8%87%AA%E5%B7%B1%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A4%A7%E8%80%83) — 770.7万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-20.md)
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
