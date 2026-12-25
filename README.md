# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-25 09:52**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [七旬老人贷款买880万保险无力续保](https://s.weibo.com/weibo?q=%23%E4%B8%83%E6%97%AC%E8%80%81%E4%BA%BA%E8%B4%B7%E6%AC%BE%E4%B9%B0880%E4%B8%87%E4%BF%9D%E9%99%A9%E6%97%A0%E5%8A%9B%E7%BB%AD%E4%BF%9D%23) — 115.2万 · 热
2. [美国孕妇吸毒后身体歪曲似丧尸](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%9B%BD%E5%AD%95%E5%A6%87%E5%90%B8%E6%AF%92%E5%90%8E%E8%BA%AB%E4%BD%93%E6%AD%AA%E6%9B%B2%E4%BC%BC%E4%B8%A7%E5%B0%B8%23) — 84.3万 · 热
3. [2026年这些纪录被刷新](https://s.weibo.com/weibo?q=%232026%E5%B9%B4%E8%BF%99%E4%BA%9B%E7%BA%AA%E5%BD%95%E8%A2%AB%E5%88%B7%E6%96%B0%23) — 63.6万
4. [王楚然星光大赏邀请函就是午餐肉](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E7%84%B6%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E9%82%80%E8%AF%B7%E5%87%BD%E5%B0%B1%E6%98%AF%E5%8D%88%E9%A4%90%E8%82%89%23) — 62.5万 · 热
5. [PEL补偿方案](https://s.weibo.com/weibo?q=%23PEL%E8%A1%A5%E5%81%BF%E6%96%B9%E6%A1%88%23) — 46.6万
6. [你跟你老公也没血脉关系](https://s.weibo.com/weibo?q=%E4%BD%A0%E8%B7%9F%E4%BD%A0%E8%80%81%E5%85%AC%E4%B9%9F%E6%B2%A1%E8%A1%80%E8%84%89%E5%85%B3%E7%B3%BB) — 46.5万 · 热
7. [卫健局介入15岁少年做CT摔落后身亡](https://s.weibo.com/weibo?q=%23%E5%8D%AB%E5%81%A5%E5%B1%80%E4%BB%8B%E5%85%A515%E5%B2%81%E5%B0%91%E5%B9%B4%E5%81%9ACT%E6%91%94%E8%90%BD%E5%90%8E%E8%BA%AB%E4%BA%A1%23) — 46.3万 · 热
8. [酒局吃一半叫你去千万别去](https://s.weibo.com/weibo?q=%E9%85%92%E5%B1%80%E5%90%83%E4%B8%80%E5%8D%8A%E5%8F%AB%E4%BD%A0%E5%8E%BB%E5%8D%83%E4%B8%87%E5%88%AB%E5%8E%BB) — 45.9万 · 新
9. [易立竞 青稚](https://s.weibo.com/weibo?q=%E6%98%93%E7%AB%8B%E7%AB%9E+%E9%9D%92%E7%A8%9A) — 36.9万 · 综艺
10. [年终奖10万到账](https://s.weibo.com/weibo?q=%E5%B9%B4%E7%BB%88%E5%A5%9610%E4%B8%87%E5%88%B0%E8%B4%A6) — 33.8万 · 新
11. [村支书被举报出轨生子当地连夜通报](https://s.weibo.com/weibo?q=%23%E6%9D%91%E6%94%AF%E4%B9%A6%E8%A2%AB%E4%B8%BE%E6%8A%A5%E5%87%BA%E8%BD%A8%E7%94%9F%E5%AD%90%E5%BD%93%E5%9C%B0%E8%BF%9E%E5%A4%9C%E9%80%9A%E6%8A%A5%23) — 33.7万 · 新
12. [金晨团队让她不要再提节目了](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%99%A8%E5%9B%A2%E9%98%9F%E8%AE%A9%E5%A5%B9%E4%B8%8D%E8%A6%81%E5%86%8D%E6%8F%90%E8%8A%82%E7%9B%AE%E4%BA%86%23) — 33.5万 · 热
13. [华为供应商被虐到崩溃](https://s.weibo.com/weibo?q=%E5%8D%8E%E4%B8%BA%E4%BE%9B%E5%BA%94%E5%95%86%E8%A2%AB%E8%99%90%E5%88%B0%E5%B4%A9%E6%BA%83) — 33.4万 · 新
14. [王楚然无妄之灾](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E7%84%B6%E6%97%A0%E5%A6%84%E4%B9%8B%E7%81%BE) — 33.1万
15. [李乃文方回应言论争议](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E4%B9%83%E6%96%87%E6%96%B9%E5%9B%9E%E5%BA%94%E8%A8%80%E8%AE%BA%E4%BA%89%E8%AE%AE%23) — 33万
16. [山姆取暖神器卖爆了](https://s.weibo.com/weibo?q=%23%E5%B1%B1%E5%A7%86%E5%8F%96%E6%9A%96%E7%A5%9E%E5%99%A8%E5%8D%96%E7%88%86%E4%BA%86%23) — 32.8万 · 新
17. [金晨说现在综艺不如从前纯粹](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%99%A8%E8%AF%B4%E7%8E%B0%E5%9C%A8%E7%BB%BC%E8%89%BA%E4%B8%8D%E5%A6%82%E4%BB%8E%E5%89%8D%E7%BA%AF%E7%B2%B9%23) — 32.6万 · 热
18. [村支书婚内出轨起诉抚养3非婚生子女](https://s.weibo.com/weibo?q=%23%E6%9D%91%E6%94%AF%E4%B9%A6%E5%A9%9A%E5%86%85%E5%87%BA%E8%BD%A8%E8%B5%B7%E8%AF%89%E6%8A%9A%E5%85%BB3%E9%9D%9E%E5%A9%9A%E7%94%9F%E5%AD%90%E5%A5%B3%23) — 32.6万
19. [张萌不认识王菲](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E8%90%8C%E4%B8%8D%E8%AE%A4%E8%AF%86%E7%8E%8B%E8%8F%B2%23) — 21.4万 · 新
20. [吴永辉将离开字节跳动](https://s.weibo.com/weibo?q=%23%E5%90%B4%E6%B0%B8%E8%BE%89%E5%B0%86%E7%A6%BB%E5%BC%80%E5%AD%97%E8%8A%82%E8%B7%B3%E5%8A%A8%23) — 21.4万
21. [沈腾马丽听到热巴杨超越名字的反应](https://s.weibo.com/weibo?q=%23%E6%B2%88%E8%85%BE%E9%A9%AC%E4%B8%BD%E5%90%AC%E5%88%B0%E7%83%AD%E5%B7%B4%E6%9D%A8%E8%B6%85%E8%B6%8A%E5%90%8D%E5%AD%97%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 21.3万 · 新
22. [22岁女生痛经连吃6年布洛芬肾坏了](https://s.weibo.com/weibo?q=%2322%E5%B2%81%E5%A5%B3%E7%94%9F%E7%97%9B%E7%BB%8F%E8%BF%9E%E5%90%836%E5%B9%B4%E5%B8%83%E6%B4%9B%E8%8A%AC%E8%82%BE%E5%9D%8F%E4%BA%86%23) — 21.3万
23. [女员工转正怀孕个体户承担高额社保](https://s.weibo.com/weibo?q=%E5%A5%B3%E5%91%98%E5%B7%A5%E8%BD%AC%E6%AD%A3%E6%80%80%E5%AD%95%E4%B8%AA%E4%BD%93%E6%88%B7%E6%89%BF%E6%8B%85%E9%AB%98%E9%A2%9D%E7%A4%BE%E4%BF%9D) — 21.2万
24. [国家发改委等七部门发文](https://s.weibo.com/weibo?q=%23%E5%9B%BD%E5%AE%B6%E5%8F%91%E6%94%B9%E5%A7%94%E7%AD%89%E4%B8%83%E9%83%A8%E9%97%A8%E5%8F%91%E6%96%87%23) — 21.2万
25. [圣诞节](https://s.weibo.com/weibo?q=%E5%9C%A3%E8%AF%9E%E8%8A%82) — 21.2万 · 新
26. [27岁未婚养姐姐孤女被说不好嫁](https://s.weibo.com/weibo?q=27%E5%B2%81%E6%9C%AA%E5%A9%9A%E5%85%BB%E5%A7%90%E5%A7%90%E5%AD%A4%E5%A5%B3%E8%A2%AB%E8%AF%B4%E4%B8%8D%E5%A5%BD%E5%AB%81) — 21.2万
27. [金靖谈多位艺人](https://s.weibo.com/weibo?q=%23%E9%87%91%E9%9D%96%E8%B0%88%E5%A4%9A%E4%BD%8D%E8%89%BA%E4%BA%BA%23) — 21.1万 · 新
28. [南方同事嫌羽绒服太长非要穿棉服](https://s.weibo.com/weibo?q=%E5%8D%97%E6%96%B9%E5%90%8C%E4%BA%8B%E5%AB%8C%E7%BE%BD%E7%BB%92%E6%9C%8D%E5%A4%AA%E9%95%BF%E9%9D%9E%E8%A6%81%E7%A9%BF%E6%A3%89%E6%9C%8D) — 21.1万
29. [难怪女明星无论多瘦脸都是饱满的](https://s.weibo.com/weibo?q=%23%E9%9A%BE%E6%80%AA%E5%A5%B3%E6%98%8E%E6%98%9F%E6%97%A0%E8%AE%BA%E5%A4%9A%E7%98%A6%E8%84%B8%E9%83%BD%E6%98%AF%E9%A5%B1%E6%BB%A1%E7%9A%84%23) — 21万 · 综艺
30. [后会友期](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F) — 21万 · 新
31. [我再也不羡慕熊能睡一整个冬天了](https://s.weibo.com/weibo?q=%23%E6%88%91%E5%86%8D%E4%B9%9F%E4%B8%8D%E7%BE%A1%E6%85%95%E7%86%8A%E8%83%BD%E7%9D%A1%E4%B8%80%E6%95%B4%E4%B8%AA%E5%86%AC%E5%A4%A9%E4%BA%86%23) — 21万
32. [ASML游说美国会保中国维修权](https://s.weibo.com/weibo?q=ASML%E6%B8%B8%E8%AF%B4%E7%BE%8E%E5%9B%BD%E4%BC%9A%E4%BF%9D%E4%B8%AD%E5%9B%BD%E7%BB%B4%E4%BF%AE%E6%9D%83) — 20.9万
33. [白小纯在告别信演的角色叫钟伟](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%9C%A8%E5%91%8A%E5%88%AB%E4%BF%A1%E6%BC%94%E7%9A%84%E8%A7%92%E8%89%B2%E5%8F%AB%E9%92%9F%E4%BC%9F%23) — 20.9万 · 新
34. [退休副总两次申请返岗被拒](https://s.weibo.com/weibo?q=%E9%80%80%E4%BC%91%E5%89%AF%E6%80%BB%E4%B8%A4%E6%AC%A1%E7%94%B3%E8%AF%B7%E8%BF%94%E5%B2%97%E8%A2%AB%E6%8B%92) — 20.3万 · 热
35. [沈腾听到马丽喊他老头的反应](https://s.weibo.com/weibo?q=%23%E6%B2%88%E8%85%BE%E5%90%AC%E5%88%B0%E9%A9%AC%E4%B8%BD%E5%96%8A%E4%BB%96%E8%80%81%E5%A4%B4%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 19.6万
36. [辛芷蕾认出自己车急喊别刮](https://s.weibo.com/weibo?q=%E8%BE%9B%E8%8A%B7%E8%95%BE%E8%AE%A4%E5%87%BA%E8%87%AA%E5%B7%B1%E8%BD%A6%E6%80%A5%E5%96%8A%E5%88%AB%E5%88%AE) — 18.2万 · 综艺
37. [德罗赞将暂时离开掘金](https://s.weibo.com/weibo?q=%23%E5%BE%B7%E7%BD%97%E8%B5%9E%E5%B0%86%E6%9A%82%E6%97%B6%E7%A6%BB%E5%BC%80%E6%8E%98%E9%87%91%23) — 17.3万 · 新
38. [俄罗斯宣布对日反制](https://s.weibo.com/weibo?q=%23%E4%BF%84%E7%BD%97%E6%96%AF%E5%AE%A3%E5%B8%83%E5%AF%B9%E6%97%A5%E5%8F%8D%E5%88%B6%23) — 17.1万 · 新
39. [中国女子印尼遭快艇螺旋桨切断身亡](https://s.weibo.com/weibo?q=%E4%B8%AD%E5%9B%BD%E5%A5%B3%E5%AD%90%E5%8D%B0%E5%B0%BC%E9%81%AD%E5%BF%AB%E8%89%87%E8%9E%BA%E6%97%8B%E6%A1%A8%E5%88%87%E6%96%AD%E8%BA%AB%E4%BA%A1) — 15.1万
40. [店家用出生4天婴儿宣传双眼皮贴](https://s.weibo.com/weibo?q=%23%E5%BA%97%E5%AE%B6%E7%94%A8%E5%87%BA%E7%94%9F4%E5%A4%A9%E5%A9%B4%E5%84%BF%E5%AE%A3%E4%BC%A0%E5%8F%8C%E7%9C%BC%E7%9A%AE%E8%B4%B4%23) — 14.9万 · 新
41. [朋友借一万我出利息让他用借呗](https://s.weibo.com/weibo?q=%E6%9C%8B%E5%8F%8B%E5%80%9F%E4%B8%80%E4%B8%87%E6%88%91%E5%87%BA%E5%88%A9%E6%81%AF%E8%AE%A9%E4%BB%96%E7%94%A8%E5%80%9F%E5%91%97) — 14.9万 · 新
42. [PEL](https://s.weibo.com/weibo?q=PEL) — 14.4万
43. [张昊玥维权被指闹得难看](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E6%98%8A%E7%8E%A5%E7%BB%B4%E6%9D%83%E8%A2%AB%E6%8C%87%E9%97%B9%E5%BE%97%E9%9A%BE%E7%9C%8B%23) — 14.3万
44. [北京WB认证暖阳全能小队长](https://s.weibo.com/weibo?q=%E5%8C%97%E4%BA%ACWB%E8%AE%A4%E8%AF%81%E6%9A%96%E9%98%B3%E5%85%A8%E8%83%BD%E5%B0%8F%E9%98%9F%E9%95%BF) — 14万 · 新
45. [印尼快艇撞香蕉船事故嫌疑人已被捕](https://s.weibo.com/weibo?q=%23%E5%8D%B0%E5%B0%BC%E5%BF%AB%E8%89%87%E6%92%9E%E9%A6%99%E8%95%89%E8%88%B9%E4%BA%8B%E6%95%85%E5%AB%8C%E7%96%91%E4%BA%BA%E5%B7%B2%E8%A2%AB%E6%8D%95%23) — 14万 · 新
46. [肖战点赞自己获奖内容](https://s.weibo.com/weibo?q=%23%E8%82%96%E6%88%98%E7%82%B9%E8%B5%9E%E8%87%AA%E5%B7%B1%E8%8E%B7%E5%A5%96%E5%86%85%E5%AE%B9%23) — 13.9万
47. [印度 歼10CE](https://s.weibo.com/weibo?q=%E5%8D%B0%E5%BA%A6+%E6%AD%BC10CE) — 12.7万
48. [熊冬眠后第一次排便痛到低吼](https://s.weibo.com/weibo?q=%E7%86%8A%E5%86%AC%E7%9C%A0%E5%90%8E%E7%AC%AC%E4%B8%80%E6%AC%A1%E6%8E%92%E4%BE%BF%E7%97%9B%E5%88%B0%E4%BD%8E%E5%90%BC) — 12.6万
49. [小鹏副董事长套现6800万](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E9%B9%8F%E5%89%AF%E8%91%A3%E4%BA%8B%E9%95%BF%E5%A5%97%E7%8E%B06800%E4%B8%87%23) — 12.3万
50. [后会友期 文吉儿](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F+%E6%96%87%E5%90%89%E5%84%BF) — 11.9万 · 热

### 抖音

1. [人民日报：“经济寒冬论”是流感病毒](https://www.douyin.com/search/%E4%BA%BA%E6%B0%91%E6%97%A5%E6%8A%A5%EF%BC%9A%E2%80%9C%E7%BB%8F%E6%B5%8E%E5%AF%92%E5%86%AC%E8%AE%BA%E2%80%9D%E6%98%AF%E6%B5%81%E6%84%9F%E7%97%85%E6%AF%92) — 1192.8万
2. [北民大四学生回应高速救火](https://www.douyin.com/search/%E5%8C%97%E6%B0%91%E5%A4%A7%E5%9B%9B%E5%AD%A6%E7%94%9F%E5%9B%9E%E5%BA%94%E9%AB%98%E9%80%9F%E6%95%91%E7%81%AB) — 1144万
3. [2026年这些纪录被刷新](https://www.douyin.com/search/2026%E5%B9%B4%E8%BF%99%E4%BA%9B%E7%BA%AA%E5%BD%95%E8%A2%AB%E5%88%B7%E6%96%B0) — 1123.8万
4. [俄乌节日停火正式启动](https://www.douyin.com/search/%E4%BF%84%E4%B9%8C%E8%8A%82%E6%97%A5%E5%81%9C%E7%81%AB%E6%AD%A3%E5%BC%8F%E5%90%AF%E5%8A%A8) — 1113万
5. [浙BA苍南81:77再胜宁波晋级](https://www.douyin.com/search/%E6%B5%99BA%E8%8B%8D%E5%8D%9781:77%E5%86%8D%E8%83%9C%E5%AE%81%E6%B3%A2%E6%99%8B%E7%BA%A7) — 1110.1万
6. [让AI给你写一封信](https://www.douyin.com/search/%E8%AE%A9AI%E7%BB%99%E4%BD%A0%E5%86%99%E4%B8%80%E5%B0%81%E4%BF%A1) — 1053万
7. [喜欢的从来不是穿搭而是感觉](https://www.douyin.com/search/%E5%96%9C%E6%AC%A2%E7%9A%84%E4%BB%8E%E6%9D%A5%E4%B8%8D%E6%98%AF%E7%A9%BF%E6%90%AD%E8%80%8C%E6%98%AF%E6%84%9F%E8%A7%89) — 1050.6万
8. [小奶酪甜品节爽吃测评](https://www.douyin.com/search/%E5%B0%8F%E5%A5%B6%E9%85%AA%E7%94%9C%E5%93%81%E8%8A%82%E7%88%BD%E5%90%83%E6%B5%8B%E8%AF%84) — 1046.8万
9. [羽绒服怎么穿得体面又保暖](https://www.douyin.com/search/%E7%BE%BD%E7%BB%92%E6%9C%8D%E6%80%8E%E4%B9%88%E7%A9%BF%E5%BE%97%E4%BD%93%E9%9D%A2%E5%8F%88%E4%BF%9D%E6%9A%96) — 932.3万
10. [我的年度美味结算画面](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E7%BE%8E%E5%91%B3%E7%BB%93%E7%AE%97%E7%94%BB%E9%9D%A2) — 929万
11. [我再也不愿见你在27年疲惫](https://www.douyin.com/search/%E6%88%91%E5%86%8D%E4%B9%9F%E4%B8%8D%E6%84%BF%E8%A7%81%E4%BD%A0%E5%9C%A827%E5%B9%B4%E7%96%B2%E6%83%AB) — 927.7万
12. [我的年度大小事](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A4%A7%E5%B0%8F%E4%BA%8B) — 920.2万
13. [新聊斋师徒默契直线升温](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E5%B8%88%E5%BE%92%E9%BB%98%E5%A5%91%E7%9B%B4%E7%BA%BF%E5%8D%87%E6%B8%A9) — 910.4万
14. [你一定觉得我坏](https://www.douyin.com/search/%E4%BD%A0%E4%B8%80%E5%AE%9A%E8%A7%89%E5%BE%97%E6%88%91%E5%9D%8F) — 910.3万
15. [美顺与长生千禧年婚礼](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%8D%83%E7%A6%A7%E5%B9%B4%E5%A9%9A%E7%A4%BC) — 888.9万
16. [新加坡巴士连撞45车 司机被击毙](https://www.douyin.com/search/%E6%96%B0%E5%8A%A0%E5%9D%A1%E5%B7%B4%E5%A3%AB%E8%BF%9E%E6%92%9E45%E8%BD%A6%20%E5%8F%B8%E6%9C%BA%E8%A2%AB%E5%87%BB%E6%AF%99) — 883.9万
17. [一颗赤子心去看更大的世界](https://www.douyin.com/search/%E4%B8%80%E9%A2%97%E8%B5%A4%E5%AD%90%E5%BF%83%E5%8E%BB%E7%9C%8B%E6%9B%B4%E5%A4%A7%E7%9A%84%E4%B8%96%E7%95%8C) — 860.1万
18. [刘浩存新剧为黄轩撑腰](https://www.douyin.com/search/%E5%88%98%E6%B5%A9%E5%AD%98%E6%96%B0%E5%89%A7%E4%B8%BA%E9%BB%84%E8%BD%A9%E6%92%91%E8%85%B0) — 848.9万
19. [鸣潮二创已经卷到做电影了](https://www.douyin.com/search/%E9%B8%A3%E6%BD%AE%E4%BA%8C%E5%88%9B%E5%B7%B2%E7%BB%8F%E5%8D%B7%E5%88%B0%E5%81%9A%E7%94%B5%E5%BD%B1%E4%BA%86) — 845.8万
20. [吕德华又来帮天蚕土豆王者冲分](https://www.douyin.com/search/%E5%90%95%E5%BE%B7%E5%8D%8E%E5%8F%88%E6%9D%A5%E5%B8%AE%E5%A4%A9%E8%9A%95%E5%9C%9F%E8%B1%86%E7%8E%8B%E8%80%85%E5%86%B2%E5%88%86) — 842万
21. [No.9卡点舞挑战](https://www.douyin.com/search/No.9%E5%8D%A1%E7%82%B9%E8%88%9E%E6%8C%91%E6%88%98) — 833.3万
22. [所有人听到易立竞来了的反应](https://www.douyin.com/search/%E6%89%80%E6%9C%89%E4%BA%BA%E5%90%AC%E5%88%B0%E6%98%93%E7%AB%8B%E7%AB%9E%E6%9D%A5%E4%BA%86%E7%9A%84%E5%8F%8D%E5%BA%94) — 830.6万
23. [虞书欣用天赋告别云初](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E7%94%A8%E5%A4%A9%E8%B5%8B%E5%91%8A%E5%88%AB%E4%BA%91%E5%88%9D) — 828.7万
24. [孙悦喊你交年度答卷](https://www.douyin.com/search/%E5%AD%99%E6%82%A6%E5%96%8A%E4%BD%A0%E4%BA%A4%E5%B9%B4%E5%BA%A6%E7%AD%94%E5%8D%B7) — 822.9万
25. [紫色大丽花多角关系太刺激](https://www.douyin.com/search/%E7%B4%AB%E8%89%B2%E5%A4%A7%E4%B8%BD%E8%8A%B1%E5%A4%9A%E8%A7%92%E5%85%B3%E7%B3%BB%E5%A4%AA%E5%88%BA%E6%BF%80) — 795.2万
26. [李蠕蠕年度街拍视频大模仿](https://www.douyin.com/search/%E6%9D%8E%E8%A0%95%E8%A0%95%E5%B9%B4%E5%BA%A6%E8%A1%97%E6%8B%8D%E8%A7%86%E9%A2%91%E5%A4%A7%E6%A8%A1%E4%BB%BF) — 785.7万
27. [赶上mejalo的末班车了](https://www.douyin.com/search/%E8%B5%B6%E4%B8%8Amejalo%E7%9A%84%E6%9C%AB%E7%8F%AD%E8%BD%A6%E4%BA%86) — 781.1万
28. [谁家的小狗在拦路](https://www.douyin.com/search/%E8%B0%81%E5%AE%B6%E7%9A%84%E5%B0%8F%E7%8B%97%E5%9C%A8%E6%8B%A6%E8%B7%AF) — 779.9万
29. [陈奕恒kisskiss](https://www.douyin.com/search/%E9%99%88%E5%A5%95%E6%81%92kisskiss) — 779.4万
30. [赵雷你在歌里加了什么](https://www.douyin.com/search/%E8%B5%B5%E9%9B%B7%E4%BD%A0%E5%9C%A8%E6%AD%8C%E9%87%8C%E5%8A%A0%E4%BA%86%E4%BB%80%E4%B9%88) — 778.8万
31. [也门首都遭多架无人机袭击](https://www.douyin.com/search/%E4%B9%9F%E9%97%A8%E9%A6%96%E9%83%BD%E9%81%AD%E5%A4%9A%E6%9E%B6%E6%97%A0%E4%BA%BA%E6%9C%BA%E8%A2%AD%E5%87%BB) — 776.9万
32. [王嘉尔给老板们交工作日报了](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E7%BB%99%E8%80%81%E6%9D%BF%E4%BB%AC%E4%BA%A4%E5%B7%A5%E4%BD%9C%E6%97%A5%E6%8A%A5%E4%BA%86) — 775.9万
33. [一年一度笑声大会爆笑开播](https://www.douyin.com/search/%E4%B8%80%E5%B9%B4%E4%B8%80%E5%BA%A6%E7%AC%91%E5%A3%B0%E5%A4%A7%E4%BC%9A%E7%88%86%E7%AC%91%E5%BC%80%E6%92%AD) — 775.7万
34. [让你模仿emoji没让你超越它](https://www.douyin.com/search/%E8%AE%A9%E4%BD%A0%E6%A8%A1%E4%BB%BFemoji%E6%B2%A1%E8%AE%A9%E4%BD%A0%E8%B6%85%E8%B6%8A%E5%AE%83) — 775.5万
35. [杜兰特率火箭大胜76人](https://www.douyin.com/search/%E6%9D%9C%E5%85%B0%E7%89%B9%E7%8E%87%E7%81%AB%E7%AE%AD%E5%A4%A7%E8%83%9C76%E4%BA%BA) — 774.9万
36. [乌拉圭1月1日起对中国公民免签](https://www.douyin.com/search/%E4%B9%8C%E6%8B%89%E5%9C%AD1%E6%9C%881%E6%97%A5%E8%B5%B7%E5%AF%B9%E4%B8%AD%E5%9B%BD%E5%85%AC%E6%B0%91%E5%85%8D%E7%AD%BE) — 773.9万
37. [AI短剧和公益的适配度](https://www.douyin.com/search/AI%E7%9F%AD%E5%89%A7%E5%92%8C%E5%85%AC%E7%9B%8A%E7%9A%84%E9%80%82%E9%85%8D%E5%BA%A6) — 773.4万
38. [尼克斯4年2.2亿续约唐斯](https://www.douyin.com/search/%E5%B0%BC%E5%85%8B%E6%96%AF4%E5%B9%B42.2%E4%BA%BF%E7%BB%AD%E7%BA%A6%E5%94%90%E6%96%AF) — 772.9万
39. [再见了离去的2026](https://www.douyin.com/search/%E5%86%8D%E8%A7%81%E4%BA%86%E7%A6%BB%E5%8E%BB%E7%9A%842026) — 772.8万
40. [这哪是打滑这分明是街舞开场](https://www.douyin.com/search/%E8%BF%99%E5%93%AA%E6%98%AF%E6%89%93%E6%BB%91%E8%BF%99%E5%88%86%E6%98%8E%E6%98%AF%E8%A1%97%E8%88%9E%E5%BC%80%E5%9C%BA) — 772.5万
41. [新聊斋副本通关解锁兰若寺](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E5%89%AF%E6%9C%AC%E9%80%9A%E5%85%B3%E8%A7%A3%E9%94%81%E5%85%B0%E8%8B%A5%E5%AF%BA) — 772.3万
42. [咖啡拉花特效挑战](https://www.douyin.com/search/%E5%92%96%E5%95%A1%E6%8B%89%E8%8A%B1%E7%89%B9%E6%95%88%E6%8C%91%E6%88%98) — 772.3万
43. [天塌下来有我的穿搭顶着](https://www.douyin.com/search/%E5%A4%A9%E5%A1%8C%E4%B8%8B%E6%9D%A5%E6%9C%89%E6%88%91%E7%9A%84%E7%A9%BF%E6%90%AD%E9%A1%B6%E7%9D%80) — 772.3万
44. [罗素兄弟回应复联5差评](https://www.douyin.com/search/%E7%BD%97%E7%B4%A0%E5%85%84%E5%BC%9F%E5%9B%9E%E5%BA%94%E5%A4%8D%E8%81%945%E5%B7%AE%E8%AF%84) — 772.2万
45. [窗外摇曳着紫色的风铃](https://www.douyin.com/search/%E7%AA%97%E5%A4%96%E6%91%87%E6%9B%B3%E7%9D%80%E7%B4%AB%E8%89%B2%E7%9A%84%E9%A3%8E%E9%93%83) — 772.2万
46. [雪中动画老黄辞别徐凤年](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E8%80%81%E9%BB%84%E8%BE%9E%E5%88%AB%E5%BE%90%E5%87%A4%E5%B9%B4) — 770.9万
47. [买束花送给自己](https://www.douyin.com/search/%E4%B9%B0%E6%9D%9F%E8%8A%B1%E9%80%81%E7%BB%99%E8%87%AA%E5%B7%B1) — 770.7万
48. [明日乐园末世无限流好爽](https://www.douyin.com/search/%E6%98%8E%E6%97%A5%E4%B9%90%E5%9B%AD%E6%9C%AB%E4%B8%96%E6%97%A0%E9%99%90%E6%B5%81%E5%A5%BD%E7%88%BD) — 770.3万
49. [杨超越温柔旗袍风完全民国大小姐](https://www.douyin.com/search/%E6%9D%A8%E8%B6%85%E8%B6%8A%E6%B8%A9%E6%9F%94%E6%97%97%E8%A2%8D%E9%A3%8E%E5%AE%8C%E5%85%A8%E6%B0%91%E5%9B%BD%E5%A4%A7%E5%B0%8F%E5%A7%90) — 769.8万
50. [闭着眼睛都能打的键盘挑战](https://www.douyin.com/search/%E9%97%AD%E7%9D%80%E7%9C%BC%E7%9D%9B%E9%83%BD%E8%83%BD%E6%89%93%E7%9A%84%E9%94%AE%E7%9B%98%E6%8C%91%E6%88%98) — 769万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-25.md)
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
