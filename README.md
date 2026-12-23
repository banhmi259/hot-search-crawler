# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-24 04:13**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [程序员被AI烤到0.74](https://s.weibo.com/weibo?q=%E7%A8%8B%E5%BA%8F%E5%91%98%E8%A2%ABAI%E7%83%A4%E5%88%B00.74) — 13.9万
2. [村驴麻辣烫商品下架](https://s.weibo.com/weibo?q=%23%E6%9D%91%E9%A9%B4%E9%BA%BB%E8%BE%A3%E7%83%AB%E5%95%86%E5%93%81%E4%B8%8B%E6%9E%B6%23) — 10万 · 热
3. [以制度确定性提振民企信心](https://s.weibo.com/weibo?q=%23%E4%BB%A5%E5%88%B6%E5%BA%A6%E7%A1%AE%E5%AE%9A%E6%80%A7%E6%8F%90%E6%8C%AF%E6%B0%91%E4%BC%81%E4%BF%A1%E5%BF%83%23) — 9.7万
4. [C罗夺得沙特超级杯冠军](https://s.weibo.com/weibo?q=%23C%E7%BD%97%E5%A4%BA%E5%BE%97%E6%B2%99%E7%89%B9%E8%B6%85%E7%BA%A7%E6%9D%AF%E5%86%A0%E5%86%9B%23) — 9.5万 · 新
5. [Anthropic宣布将对人类实施知识禁运](https://s.weibo.com/weibo?q=%23Anthropic%E5%AE%A3%E5%B8%83%E5%B0%86%E5%AF%B9%E4%BA%BA%E7%B1%BB%E5%AE%9E%E6%96%BD%E7%9F%A5%E8%AF%86%E7%A6%81%E8%BF%90%23) — 8万
6. [赵丽颖一级演员](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E4%B8%80%E7%BA%A7%E6%BC%94%E5%91%98%23) — 7.8万 · 热
7. [金靖说不去拍戏可能连配角都保不住了](https://s.weibo.com/weibo?q=%23%E9%87%91%E9%9D%96%E8%AF%B4%E4%B8%8D%E5%8E%BB%E6%8B%8D%E6%88%8F%E5%8F%AF%E8%83%BD%E8%BF%9E%E9%85%8D%E8%A7%92%E9%83%BD%E4%BF%9D%E4%B8%8D%E4%BD%8F%E4%BA%86%23) — 7.7万 · 热
8. [郭二娃被执行死刑](https://s.weibo.com/weibo?q=%23%E9%83%AD%E4%BA%8C%E5%A8%83%E8%A2%AB%E6%89%A7%E8%A1%8C%E6%AD%BB%E5%88%91%23) — 7.2万 · 热
9. [张萌给白小纯当保镖](https://s.weibo.com/weibo?q=%E5%BC%A0%E8%90%8C%E7%BB%99%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%BD%93%E4%BF%9D%E9%95%96) — 5.9万
10. [山西运城一厂区爆炸](https://s.weibo.com/weibo?q=%23%E5%B1%B1%E8%A5%BF%E8%BF%90%E5%9F%8E%E4%B8%80%E5%8E%82%E5%8C%BA%E7%88%86%E7%82%B8%23) — 5.9万
11. [丈夫裸辞半年妻子想离婚却离不起](https://s.weibo.com/weibo?q=%E4%B8%88%E5%A4%AB%E8%A3%B8%E8%BE%9E%E5%8D%8A%E5%B9%B4%E5%A6%BB%E5%AD%90%E6%83%B3%E7%A6%BB%E5%A9%9A%E5%8D%B4%E7%A6%BB%E4%B8%8D%E8%B5%B7) — 5.7万 · 热
12. [郭艾伦说打了十多年最后换来几百条罪名](https://s.weibo.com/weibo?q=%23%E9%83%AD%E8%89%BE%E4%BC%A6%E8%AF%B4%E6%89%93%E4%BA%86%E5%8D%81%E5%A4%9A%E5%B9%B4%E6%9C%80%E5%90%8E%E6%8D%A2%E6%9D%A5%E5%87%A0%E7%99%BE%E6%9D%A1%E7%BD%AA%E5%90%8D%23) — 5.7万
13. [青稚和AG的关系之前不是挺好的吗](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E5%92%8CAG%E7%9A%84%E5%85%B3%E7%B3%BB%E4%B9%8B%E5%89%8D%E4%B8%8D%E6%98%AF%E6%8C%BA%E5%A5%BD%E7%9A%84%E5%90%97%23) — 5.4万
14. [A股 芯片](https://s.weibo.com/weibo?q=A%E8%82%A1+%E8%8A%AF%E7%89%87) — 5.3万
15. [恨意是真的不离婚也是理性的](https://s.weibo.com/weibo?q=%E6%81%A8%E6%84%8F%E6%98%AF%E7%9C%9F%E7%9A%84%E4%B8%8D%E7%A6%BB%E5%A9%9A%E4%B9%9F%E6%98%AF%E7%90%86%E6%80%A7%E7%9A%84) — 5万
16. [王子璇又在台上忙活](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AD%90%E7%92%87%E5%8F%88%E5%9C%A8%E5%8F%B0%E4%B8%8A%E5%BF%99%E6%B4%BB%23) — 4.6万
17. [追觅 迪士尼](https://s.weibo.com/weibo?q=%E8%BF%BD%E8%A7%85+%E8%BF%AA%E5%A3%AB%E5%B0%BC) — 4.6万
18. [芭莎大合影厉娜白小纯站最角落](https://s.weibo.com/weibo?q=%23%E8%8A%AD%E8%8E%8E%E5%A4%A7%E5%90%88%E5%BD%B1%E5%8E%89%E5%A8%9C%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%AB%99%E6%9C%80%E8%A7%92%E8%90%BD%23) — 4.3万
19. [白鹿撒娇裙子开了](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E6%92%92%E5%A8%87%E8%A3%99%E5%AD%90%E5%BC%80%E4%BA%86%23) — 4.2万
20. [香港屯门沙井挖出55块人类骸骨](https://s.weibo.com/weibo?q=%23%E9%A6%99%E6%B8%AF%E5%B1%AF%E9%97%A8%E6%B2%99%E4%BA%95%E6%8C%96%E5%87%BA55%E5%9D%97%E4%BA%BA%E7%B1%BB%E9%AA%B8%E9%AA%A8%23) — 4万
21. [青稚 果盘](https://s.weibo.com/weibo?q=%E9%9D%92%E7%A8%9A+%E6%9E%9C%E7%9B%98) — 4万 · 热
22. [原来吃火锅蘸油碟是有说法的](https://s.weibo.com/weibo?q=%E5%8E%9F%E6%9D%A5%E5%90%83%E7%81%AB%E9%94%85%E8%98%B8%E6%B2%B9%E7%A2%9F%E6%98%AF%E6%9C%89%E8%AF%B4%E6%B3%95%E7%9A%84) — 4万
23. [马天宇叫白小纯宝贝疙瘩](https://s.weibo.com/weibo?q=%23%E9%A9%AC%E5%A4%A9%E5%AE%87%E5%8F%AB%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%AE%9D%E8%B4%9D%E7%96%99%E7%98%A9%23) — 3.9万
24. [TTG巅峰对决新阵容](https://s.weibo.com/weibo?q=%23TTG%E5%B7%85%E5%B3%B0%E5%AF%B9%E5%86%B3%E6%96%B0%E9%98%B5%E5%AE%B9%23) — 3.9万 · 新
25. [肉眼可见孙千的时尚资源好起来了](https://s.weibo.com/weibo?q=%23%E8%82%89%E7%9C%BC%E5%8F%AF%E8%A7%81%E5%AD%99%E5%8D%83%E7%9A%84%E6%97%B6%E5%B0%9A%E8%B5%84%E6%BA%90%E5%A5%BD%E8%B5%B7%E6%9D%A5%E4%BA%86%23) — 3.9万
26. [虞书欣贴脸开大林更新好敢说](https://s.weibo.com/weibo?q=%23%E8%99%9E%E4%B9%A6%E6%AC%A3%E8%B4%B4%E8%84%B8%E5%BC%80%E5%A4%A7%E6%9E%97%E6%9B%B4%E6%96%B0%E5%A5%BD%E6%95%A2%E8%AF%B4%23) — 3.8万 · 综艺
27. [上海深夜打车等1个半小时](https://s.weibo.com/weibo?q=%23%E4%B8%8A%E6%B5%B7%E6%B7%B1%E5%A4%9C%E6%89%93%E8%BD%A6%E7%AD%891%E4%B8%AA%E5%8D%8A%E5%B0%8F%E6%97%B6%23) — 3.7万 · 新
28. [白小纯内场](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%86%85%E5%9C%BA%23) — 3.6万
29. [住院114天44万账单自付9万4](https://s.weibo.com/weibo?q=%E4%BD%8F%E9%99%A2114%E5%A4%A944%E4%B8%87%E8%B4%A6%E5%8D%95%E8%87%AA%E4%BB%989%E4%B8%874) — 3.6万
30. [C罗率队打破50年魔咒夺冠](https://s.weibo.com/weibo?q=C%E7%BD%97%E7%8E%87%E9%98%9F%E6%89%93%E7%A0%B450%E5%B9%B4%E9%AD%94%E5%92%92%E5%A4%BA%E5%86%A0) — 3.6万 · 新
31. [怪不得爸妈觉得我们上班不累](https://s.weibo.com/weibo?q=%23%E6%80%AA%E4%B8%8D%E5%BE%97%E7%88%B8%E5%A6%88%E8%A7%89%E5%BE%97%E6%88%91%E4%BB%AC%E4%B8%8A%E7%8F%AD%E4%B8%8D%E7%B4%AF%23) — 3.6万
32. [新绛爆炸至少造成2人死亡](https://s.weibo.com/weibo?q=%23%E6%96%B0%E7%BB%9B%E7%88%86%E7%82%B8%E8%87%B3%E5%B0%91%E9%80%A0%E6%88%902%E4%BA%BA%E6%AD%BB%E4%BA%A1%23) — 3.6万
33. [TTG让三追四WB](https://s.weibo.com/weibo?q=%23TTG%E8%AE%A9%E4%B8%89%E8%BF%BD%E5%9B%9BWB%23) — 3.6万
34. [王子璇张萌厉娜现在就要看到这条](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AD%90%E7%92%87%E5%BC%A0%E8%90%8C%E5%8E%89%E5%A8%9C%E7%8E%B0%E5%9C%A8%E5%B0%B1%E8%A6%81%E7%9C%8B%E5%88%B0%E8%BF%99%E6%9D%A1%23) — 3.6万
35. [蒙淇淇说云初令成绩让不少人破防](https://s.weibo.com/weibo?q=%23%E8%92%99%E6%B7%87%E6%B7%87%E8%AF%B4%E4%BA%91%E5%88%9D%E4%BB%A4%E6%88%90%E7%BB%A9%E8%AE%A9%E4%B8%8D%E5%B0%91%E4%BA%BA%E7%A0%B4%E9%98%B2%23) — 3.6万
36. [薛仁雅感谢的话说了无数遍](https://s.weibo.com/weibo?q=%23%E8%96%9B%E4%BB%81%E9%9B%85%E6%84%9F%E8%B0%A2%E7%9A%84%E8%AF%9D%E8%AF%B4%E4%BA%86%E6%97%A0%E6%95%B0%E9%81%8D%23) — 3.6万
37. [羽绒服千万别送去干洗](https://s.weibo.com/weibo?q=%23%E7%BE%BD%E7%BB%92%E6%9C%8D%E5%8D%83%E4%B8%87%E5%88%AB%E9%80%81%E5%8E%BB%E5%B9%B2%E6%B4%97%23) — 3.3万
38. [刘宇宁给金靖发开推团彩排视频](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%AE%87%E5%AE%81%E7%BB%99%E9%87%91%E9%9D%96%E5%8F%91%E5%BC%80%E6%8E%A8%E5%9B%A2%E5%BD%A9%E6%8E%92%E8%A7%86%E9%A2%91%23) — 3.3万
39. [LPL选手年度报告](https://s.weibo.com/weibo?q=%23LPL%E9%80%89%E6%89%8B%E5%B9%B4%E5%BA%A6%E6%8A%A5%E5%91%8A%23) — 3.1万 · 新
40. [DeepSeek开到1000万招人](https://s.weibo.com/weibo?q=%23DeepSeek%E5%BC%80%E5%88%B01000%E4%B8%87%E6%8B%9B%E4%BA%BA%23) — 3.1万
41. [郭艾伦直播](https://s.weibo.com/weibo?q=%E9%83%AD%E8%89%BE%E4%BC%A6%E7%9B%B4%E6%92%AD) — 3.1万
42. [后会友期全员上桌](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E5%85%A8%E5%91%98%E4%B8%8A%E6%A1%8C) — 3.1万 · 综艺
43. [红果短剧严管AI短剧](https://s.weibo.com/weibo?q=%E7%BA%A2%E6%9E%9C%E7%9F%AD%E5%89%A7%E4%B8%A5%E7%AE%A1AI%E7%9F%AD%E5%89%A7) — 2.9万
44. [郭艾伦回应缺席哈德森退役仪式](https://s.weibo.com/weibo?q=%23%E9%83%AD%E8%89%BE%E4%BC%A6%E5%9B%9E%E5%BA%94%E7%BC%BA%E5%B8%AD%E5%93%88%E5%BE%B7%E6%A3%AE%E9%80%80%E5%BD%B9%E4%BB%AA%E5%BC%8F%23) — 2.8万
45. [微博时尚盛典内场](https://s.weibo.com/weibo?q=%E5%BE%AE%E5%8D%9A%E6%97%B6%E5%B0%9A%E7%9B%9B%E5%85%B8%E5%86%85%E5%9C%BA) — 2.8万
46. [恋与深空展现长线运营决心](https://s.weibo.com/weibo?q=%23%E6%81%8B%E4%B8%8E%E6%B7%B1%E7%A9%BA%E5%B1%95%E7%8E%B0%E9%95%BF%E7%BA%BF%E8%BF%90%E8%90%A5%E5%86%B3%E5%BF%83%23) — 2.7万
47. [恋与深空三周年送100抽](https://s.weibo.com/weibo?q=%E6%81%8B%E4%B8%8E%E6%B7%B1%E7%A9%BA%E4%B8%89%E5%91%A8%E5%B9%B4%E9%80%81100%E6%8A%BD) — 2.7万
48. [恋与深空](https://s.weibo.com/weibo?q=%E6%81%8B%E4%B8%8E%E6%B7%B1%E7%A9%BA) — 2.7万
49. [白敬亭沈腾开公司叫开门见衫](https://s.weibo.com/weibo?q=%23%E7%99%BD%E6%95%AC%E4%BA%AD%E6%B2%88%E8%85%BE%E5%BC%80%E5%85%AC%E5%8F%B8%E5%8F%AB%E5%BC%80%E9%97%A8%E8%A7%81%E8%A1%AB%23) — 2.7万
50. [微博时尚盛典](https://s.weibo.com/weibo?q=%E5%BE%AE%E5%8D%9A%E6%97%B6%E5%B0%9A%E7%9B%9B%E5%85%B8) — 2.7万

### 抖音

1. [巴西就迫害9名中国公民正式道歉](https://www.douyin.com/search/%E5%B7%B4%E8%A5%BF%E5%B0%B1%E8%BF%AB%E5%AE%B39%E5%90%8D%E4%B8%AD%E5%9B%BD%E5%85%AC%E6%B0%91%E6%AD%A3%E5%BC%8F%E9%81%93%E6%AD%89) — 1161.7万
2. [山西新绛爆炸至少造成2人死亡](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E6%96%B0%E7%BB%9B%E7%88%86%E7%82%B8%E8%87%B3%E5%B0%91%E9%80%A0%E6%88%902%E4%BA%BA%E6%AD%BB%E4%BA%A1) — 1145万
3. [人工智能从会答题走向能办事](https://www.douyin.com/search/%E4%BA%BA%E5%B7%A5%E6%99%BA%E8%83%BD%E4%BB%8E%E4%BC%9A%E7%AD%94%E9%A2%98%E8%B5%B0%E5%90%91%E8%83%BD%E5%8A%9E%E4%BA%8B) — 1132.2万
4. [沙超杯决赛吉达国民vs利雅得胜利](https://www.douyin.com/search/%E6%B2%99%E8%B6%85%E6%9D%AF%E5%86%B3%E8%B5%9B%E5%90%89%E8%BE%BE%E5%9B%BD%E6%B0%91vs%E5%88%A9%E9%9B%85%E5%BE%97%E8%83%9C%E5%88%A9) — 1127.8万
5. [LPL联盟之夜](https://www.douyin.com/search/LPL%E8%81%94%E7%9B%9F%E4%B9%8B%E5%A4%9C) — 1058.2万
6. [长春莲花山滑雪场游客伤情稳定](https://www.douyin.com/search/%E9%95%BF%E6%98%A5%E8%8E%B2%E8%8A%B1%E5%B1%B1%E6%BB%91%E9%9B%AA%E5%9C%BA%E6%B8%B8%E5%AE%A2%E4%BC%A4%E6%83%85%E7%A8%B3%E5%AE%9A) — 1041.8万
7. [武切维奇被捕如何影响局势](https://www.douyin.com/search/%E6%AD%A6%E5%88%87%E7%BB%B4%E5%A5%87%E8%A2%AB%E6%8D%95%E5%A6%82%E4%BD%95%E5%BD%B1%E5%93%8D%E5%B1%80%E5%8A%BF) — 929万
8. [俄军72小时攻克奥列霍沃](https://www.douyin.com/search/%E4%BF%84%E5%86%9B72%E5%B0%8F%E6%97%B6%E6%94%BB%E5%85%8B%E5%A5%A5%E5%88%97%E9%9C%8D%E6%B2%83) — 926.6万
9. [起底被罚5亿的在华日企](https://www.douyin.com/search/%E8%B5%B7%E5%BA%95%E8%A2%AB%E7%BD%9A5%E4%BA%BF%E7%9A%84%E5%9C%A8%E5%8D%8E%E6%97%A5%E4%BC%81) — 926.4万
10. [吕德华帮天蚕土豆王者上分](https://www.douyin.com/search/%E5%90%95%E5%BE%B7%E5%8D%8E%E5%B8%AE%E5%A4%A9%E8%9A%95%E5%9C%9F%E8%B1%86%E7%8E%8B%E8%80%85%E4%B8%8A%E5%88%86) — 925万
11. [重庆原市长胡衡华被双开](https://www.douyin.com/search/%E9%87%8D%E5%BA%86%E5%8E%9F%E5%B8%82%E9%95%BF%E8%83%A1%E8%A1%A1%E5%8D%8E%E8%A2%AB%E5%8F%8C%E5%BC%80) — 921.8万
12. [一条小团团版葬爱家族](https://www.douyin.com/search/%E4%B8%80%E6%9D%A1%E5%B0%8F%E5%9B%A2%E5%9B%A2%E7%89%88%E8%91%AC%E7%88%B1%E5%AE%B6%E6%97%8F) — 919.4万
13. [2026最会用AI的普通人出现了](https://www.douyin.com/search/2026%E6%9C%80%E4%BC%9A%E7%94%A8AI%E7%9A%84%E6%99%AE%E9%80%9A%E4%BA%BA%E5%87%BA%E7%8E%B0%E4%BA%86) — 899.6万
14. [山西运城一厂区发生爆炸](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E8%BF%90%E5%9F%8E%E4%B8%80%E5%8E%82%E5%8C%BA%E5%8F%91%E7%94%9F%E7%88%86%E7%82%B8) — 884.1万
15. [雪中动画老黄辞别徐凤年](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E8%80%81%E9%BB%84%E8%BE%9E%E5%88%AB%E5%BE%90%E5%87%A4%E5%B9%B4) — 874.4万
16. [喜羊羊与灰太狼的年终回信](https://www.douyin.com/search/%E5%96%9C%E7%BE%8A%E7%BE%8A%E4%B8%8E%E7%81%B0%E5%A4%AA%E7%8B%BC%E7%9A%84%E5%B9%B4%E7%BB%88%E5%9B%9E%E4%BF%A1) — 833.5万
17. [美国著名演员伊斯特伍德去世](https://www.douyin.com/search/%E7%BE%8E%E5%9B%BD%E8%91%97%E5%90%8D%E6%BC%94%E5%91%98%E4%BC%8A%E6%96%AF%E7%89%B9%E4%BC%8D%E5%BE%B7%E5%8E%BB%E4%B8%96) — 825.3万
18. [Coke杯参赛选手公布](https://www.douyin.com/search/Coke%E6%9D%AF%E5%8F%82%E8%B5%9B%E9%80%89%E6%89%8B%E5%85%AC%E5%B8%83) — 784万
19. [冬天的牛羊肉火锅馋很久了](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E7%9A%84%E7%89%9B%E7%BE%8A%E8%82%89%E7%81%AB%E9%94%85%E9%A6%8B%E5%BE%88%E4%B9%85%E4%BA%86) — 783.6万
20. [美顺与长生过日子烟火气](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E8%BF%87%E6%97%A5%E5%AD%90%E7%83%9F%E7%81%AB%E6%B0%94) — 782.5万
21. [抖王杯四强诞生](https://www.douyin.com/search/%E6%8A%96%E7%8E%8B%E6%9D%AF%E5%9B%9B%E5%BC%BA%E8%AF%9E%E7%94%9F) — 779.5万
22. [全网进入自制喜羊羊版羊年贺喜](https://www.douyin.com/search/%E5%85%A8%E7%BD%91%E8%BF%9B%E5%85%A5%E8%87%AA%E5%88%B6%E5%96%9C%E7%BE%8A%E7%BE%8A%E7%89%88%E7%BE%8A%E5%B9%B4%E8%B4%BA%E5%96%9C) — 777.3万
23. [定格一张2026绝版照片](https://www.douyin.com/search/%E5%AE%9A%E6%A0%BC%E4%B8%80%E5%BC%A02026%E7%BB%9D%E7%89%88%E7%85%A7%E7%89%87) — 776.9万
24. [谁家的小狗在拦路](https://www.douyin.com/search/%E8%B0%81%E5%AE%B6%E7%9A%84%E5%B0%8F%E7%8B%97%E5%9C%A8%E6%8B%A6%E8%B7%AF) — 776.7万
25. [挑战吃饭时拜堂不被发现](https://www.douyin.com/search/%E6%8C%91%E6%88%98%E5%90%83%E9%A5%AD%E6%97%B6%E6%8B%9C%E5%A0%82%E4%B8%8D%E8%A2%AB%E5%8F%91%E7%8E%B0) — 776.5万
26. [这古早游戏立绘太对味了](https://www.douyin.com/search/%E8%BF%99%E5%8F%A4%E6%97%A9%E6%B8%B8%E6%88%8F%E7%AB%8B%E7%BB%98%E5%A4%AA%E5%AF%B9%E5%91%B3%E4%BA%86) — 775.2万
27. [回到18岁的birthday](https://www.douyin.com/search/%E5%9B%9E%E5%88%B018%E5%B2%81%E7%9A%84birthday) — 774.7万
28. [姜添唱歌实力永远被偏爱](https://www.douyin.com/search/%E5%A7%9C%E6%B7%BB%E5%94%B1%E6%AD%8C%E5%AE%9E%E5%8A%9B%E6%B0%B8%E8%BF%9C%E8%A2%AB%E5%81%8F%E7%88%B1) — 774万
29. [窗外摇曳着紫色的风铃](https://www.douyin.com/search/%E7%AA%97%E5%A4%96%E6%91%87%E6%9B%B3%E7%9D%80%E7%B4%AB%E8%89%B2%E7%9A%84%E9%A3%8E%E9%93%83) — 773.4万
30. [本科摆烂之人说要改名了](https://www.douyin.com/search/%E6%9C%AC%E7%A7%91%E6%91%86%E7%83%82%E4%B9%8B%E4%BA%BA%E8%AF%B4%E8%A6%81%E6%94%B9%E5%90%8D%E4%BA%86) — 772.2万
31. [这个生肖让大人集体想起童年](https://www.douyin.com/search/%E8%BF%99%E4%B8%AA%E7%94%9F%E8%82%96%E8%AE%A9%E5%A4%A7%E4%BA%BA%E9%9B%86%E4%BD%93%E6%83%B3%E8%B5%B7%E7%AB%A5%E5%B9%B4) — 771.9万
32. [恋与深空三周年大婚盛典](https://www.douyin.com/search/%E6%81%8B%E4%B8%8E%E6%B7%B1%E7%A9%BA%E4%B8%89%E5%91%A8%E5%B9%B4%E5%A4%A7%E5%A9%9A%E7%9B%9B%E5%85%B8) — 771.9万
33. [为了抖王杯四强真燃尽了](https://www.douyin.com/search/%E4%B8%BA%E4%BA%86%E6%8A%96%E7%8E%8B%E6%9D%AF%E5%9B%9B%E5%BC%BA%E7%9C%9F%E7%87%83%E5%B0%BD%E4%BA%86) — 771.7万
34. [2026敬每一个认真生活的你](https://www.douyin.com/search/2026%E6%95%AC%E6%AF%8F%E4%B8%80%E4%B8%AA%E8%AE%A4%E7%9C%9F%E7%94%9F%E6%B4%BB%E7%9A%84%E4%BD%A0) — 771.4万
35. [这哪是打滑这分明是街舞开场](https://www.douyin.com/search/%E8%BF%99%E5%93%AA%E6%98%AF%E6%89%93%E6%BB%91%E8%BF%99%E5%88%86%E6%98%8E%E6%98%AF%E8%A1%97%E8%88%9E%E5%BC%80%E5%9C%BA) — 771.2万
36. [抖王杯神人队太有活了](https://www.douyin.com/search/%E6%8A%96%E7%8E%8B%E6%9D%AF%E7%A5%9E%E4%BA%BA%E9%98%9F%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) — 771.2万
37. [徐刘蔚严重违纪违法被双开](https://www.douyin.com/search/%E5%BE%90%E5%88%98%E8%94%9A%E4%B8%A5%E9%87%8D%E8%BF%9D%E7%BA%AA%E8%BF%9D%E6%B3%95%E8%A2%AB%E5%8F%8C%E5%BC%80) — 771.1万
38. [闭着眼睛都能打的键盘挑战](https://www.douyin.com/search/%E9%97%AD%E7%9D%80%E7%9C%BC%E7%9D%9B%E9%83%BD%E8%83%BD%E6%89%93%E7%9A%84%E9%94%AE%E7%9B%98%E6%8C%91%E6%88%98) — 771.1万
39. [李乃文吐槽演员不对词不走戏](https://www.douyin.com/search/%E6%9D%8E%E4%B9%83%E6%96%87%E5%90%90%E6%A7%BD%E6%BC%94%E5%91%98%E4%B8%8D%E5%AF%B9%E8%AF%8D%E4%B8%8D%E8%B5%B0%E6%88%8F) — 770.3万
40. [天塌下来有我的穿搭顶着](https://www.douyin.com/search/%E5%A4%A9%E5%A1%8C%E4%B8%8B%E6%9D%A5%E6%9C%89%E6%88%91%E7%9A%84%E7%A9%BF%E6%90%AD%E9%A1%B6%E7%9D%80) — 769.8万
41. [秋冬轻奢高质感穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E8%BD%BB%E5%A5%A2%E9%AB%98%E8%B4%A8%E6%84%9F%E7%A9%BF%E6%90%AD) — 769.4万
42. [复联的伏笔越扒越多](https://www.douyin.com/search/%E5%A4%8D%E8%81%94%E7%9A%84%E4%BC%8F%E7%AC%94%E8%B6%8A%E6%89%92%E8%B6%8A%E5%A4%9A) — 769.4万
43. [当我把毛茸茸融入韩系穿搭](https://www.douyin.com/search/%E5%BD%93%E6%88%91%E6%8A%8A%E6%AF%9B%E8%8C%B8%E8%8C%B8%E8%9E%8D%E5%85%A5%E9%9F%A9%E7%B3%BB%E7%A9%BF%E6%90%AD) — 769.2万
44. [新聊斋悬崖杀妻细思极恐](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E6%82%AC%E5%B4%96%E6%9D%80%E5%A6%BB%E7%BB%86%E6%80%9D%E6%9E%81%E6%81%90) — 769万
45. [Meta首席AI官回顾Muse如何诞生](https://www.douyin.com/search/Meta%E9%A6%96%E5%B8%ADAI%E5%AE%98%E5%9B%9E%E9%A1%BEMuse%E5%A6%82%E4%BD%95%E8%AF%9E%E7%94%9F) — 768.6万
46. [我被旋转椅恶魔小猫盯上了](https://www.douyin.com/search/%E6%88%91%E8%A2%AB%E6%97%8B%E8%BD%AC%E6%A4%85%E6%81%B6%E9%AD%94%E5%B0%8F%E7%8C%AB%E7%9B%AF%E4%B8%8A%E4%BA%86) — 768.2万
47. [这些新手宝藏我先冲了](https://www.douyin.com/search/%E8%BF%99%E4%BA%9B%E6%96%B0%E6%89%8B%E5%AE%9D%E8%97%8F%E6%88%91%E5%85%88%E5%86%B2%E4%BA%86) — 768万
48. [厚灰美学穿搭你崛起吧](https://www.douyin.com/search/%E5%8E%9A%E7%81%B0%E7%BE%8E%E5%AD%A6%E7%A9%BF%E6%90%AD%E4%BD%A0%E5%B4%9B%E8%B5%B7%E5%90%A7) — 767.9万
49. [买束花送给自己](https://www.douyin.com/search/%E4%B9%B0%E6%9D%9F%E8%8A%B1%E9%80%81%E7%BB%99%E8%87%AA%E5%B7%B1) — 767.4万
50. [陈思罕cha了pop](https://www.douyin.com/search/%E9%99%88%E6%80%9D%E7%BD%95cha%E4%BA%86pop) — 767.2万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-24.md)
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
