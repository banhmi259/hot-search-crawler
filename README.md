# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> Cập nhật: **2026-12-30 17:30** (giờ Bắc Kinh)

## Bảng lúc quét

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | ⚽ Thể thao | [浓眉加盟勇士](https://www.douyin.com/search/%E6%B5%93%E7%9C%89%E5%8A%A0%E7%9B%9F%E5%8B%87%E5%A3%AB) | Nhưng Mày Gia Nhập Warriors | 1180.3万 |
| 2 | 🔥 Trend/Khác | [过年气氛组炒货已就位](https://www.douyin.com/search/%E8%BF%87%E5%B9%B4%E6%B0%94%E6%B0%9B%E7%BB%84%E7%82%92%E8%B4%A7%E5%B7%B2%E5%B0%B1%E4%BD%8D) | Nhóm không khí Tết đã sẵn sàng hàng rang | 1134万 |
| 3 | 🔥 Trend/Khác | [我国财政金融促内需组合拳来了](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E8%B4%A2%E6%94%BF%E9%87%91%E8%9E%8D%E4%BF%83%E5%86%85%E9%9C%80%E7%BB%84%E5%90%88%E6%8B%B3%E6%9D%A5%E4%BA%86) | Chính sách tài chính tiền tệ kích cầu nội địa của Trung Quốc đã đến | 1126.1万 |
| 4 | 🔥 Trend/Khác | [明年哪些消费能享“国补”](https://www.douyin.com/search/%E6%98%8E%E5%B9%B4%E5%93%AA%E4%BA%9B%E6%B6%88%E8%B4%B9%E8%83%BD%E4%BA%AB%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D) | Năm sau những khoản tiêu dùng nào được hưởng trợ cấp quốc gia | 1120万 |
| 5 | 📰 Thời sự | [洪磊任外交部副部长](https://www.douyin.com/search/%E6%B4%AA%E7%A3%8A%E4%BB%BB%E5%A4%96%E4%BA%A4%E9%83%A8%E5%89%AF%E9%83%A8%E9%95%BF) | Hồng Lôi nhậm chức Thứ trưởng Bộ Ngoại giao | 1053.1万 |
| 6 | 🔥 Trend/Khác | [小蛋糕才是糕手跨年硬通货](https://www.douyin.com/search/%E5%B0%8F%E8%9B%8B%E7%B3%95%E6%89%8D%E6%98%AF%E7%B3%95%E6%89%8B%E8%B7%A8%E5%B9%B4%E7%A1%AC%E9%80%9A%E8%B4%A7) | Bánh kem nhỏ mới là hàng cứng đón giao thừa | 1052.8万 |
| 7 | 🔥 Trend/Khác | [古巴驻华大使感谢中方支持](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E9%A9%BB%E5%8D%8E%E5%A4%A7%E4%BD%BF%E6%84%9F%E8%B0%A2%E4%B8%AD%E6%96%B9%E6%94%AF%E6%8C%81) | Đại sứ Cuba tại Trung Quốc cảm ơn sự ủng hộ của Trung Quốc | 935.2万 |
| 8 | ⚽ Thể thao | [追梦结束14年勇士生涯](https://www.douyin.com/search/%E8%BF%BD%E6%A2%A6%E7%BB%93%E6%9D%9F14%E5%B9%B4%E5%8B%87%E5%A3%AB%E7%94%9F%E6%B6%AF) | Draymond kết thúc 14 năm sự nghiệp ở Warriors | 932.7万 |
| 9 | ⚽ Thể thao | [湖人主场大胜火箭](https://www.douyin.com/search/%E6%B9%96%E4%BA%BA%E4%B8%BB%E5%9C%BA%E5%A4%A7%E8%83%9C%E7%81%AB%E7%AE%AD) | Lakers thắng đậm Rockets trên sân nhà | 927.9万 |
| 10 | 🔥 Trend/Khác | [后来就2027了](https://www.douyin.com/search/%E5%90%8E%E6%9D%A5%E5%B0%B12027%E4%BA%86) | Rồi thế là đến 2027 | 927.9万 |
| 11 | 🔥 Trend/Khác | [福建省纪委原书记魏晓奎被查](https://www.douyin.com/search/%E7%A6%8F%E5%BB%BA%E7%9C%81%E7%BA%AA%E5%A7%94%E5%8E%9F%E4%B9%A6%E8%AE%B0%E9%AD%8F%E6%99%93%E5%A5%8E%E8%A2%AB%E6%9F%A5) | Nguyên Bí thư Ủy ban Kiểm kỷ tỉnh Phúc Kiến Ngụy Hiểu Khuê bị điều tra | 924.3万 |
| 12 | 🎮 Game/Anime | [火影创作者年会太有活了](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%88%9B%E4%BD%9C%E8%80%85%E5%B9%B4%E4%BC%9A%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) | Hội nghị thường niên nhà sáng tạo Naruto quá sôi động | 924.2万 |
| 13 | 🎮 Game/Anime | [愤怒的小鸟游戏上线](https://www.douyin.com/search/%E6%84%A4%E6%80%92%E7%9A%84%E5%B0%8F%E9%B8%9F%E6%B8%B8%E6%88%8F%E4%B8%8A%E7%BA%BF) | Game Angry Birds chính thức ra mắt | 915.8万 |
| 14 | 🔥 Trend/Khác | [年末将至请健康请幸福请顺利](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E5%B0%86%E8%87%B3%E8%AF%B7%E5%81%A5%E5%BA%B7%E8%AF%B7%E5%B9%B8%E7%A6%8F%E8%AF%B7%E9%A1%BA%E5%88%A9) | Cuối năm đến rồi, chúc khỏe mạnh, hạnh phúc, thuận lợi | 910.8万 |
| 15 | 🔥 Trend/Khác | [2026不扫兴2027更尽兴](https://www.douyin.com/search/2026%E4%B8%8D%E6%89%AB%E5%85%B42027%E6%9B%B4%E5%B0%BD%E5%85%B4) | 2026 không cụt hứng, 2027 càng vui trọn vẹn | 909.9万 |
| 16 | 📰 Thời sự | [详解2027年“国补”政策](https://www.douyin.com/search/%E8%AF%A6%E8%A7%A32027%E5%B9%B4%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D%E6%94%BF%E7%AD%96) | Giải thích chi tiết chính sách trợ cấp quốc gia năm 2027 | 902.3万 |
| 17 | 🔥 Trend/Khác | [下周的事我们明年再聊](https://www.douyin.com/search/%E4%B8%8B%E5%91%A8%E7%9A%84%E4%BA%8B%E6%88%91%E4%BB%AC%E6%98%8E%E5%B9%B4%E5%86%8D%E8%81%8A) | Chuyện tuần sau sang năm mình bàn tiếp | 898.7万 |
| 18 | 🔥 Trend/Khác | [我的2026再见啦](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%86%8D%E8%A7%81%E5%95%A6) | Tạm biệt năm 2026 của tôi | 885万 |
| 19 | 🔥 Trend/Khác | [心中之城的2026年终总结](https://www.douyin.com/search/%E5%BF%83%E4%B8%AD%E4%B9%8B%E5%9F%8E%E7%9A%842026%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm 2026 của Thành phố trong tim | 871.2万 |
| 20 | 🔥 Trend/Khác | [周杰伦新歌摇滚圣徒上线](https://www.douyin.com/search/%E5%91%A8%E6%9D%B0%E4%BC%A6%E6%96%B0%E6%AD%8C%E6%91%87%E6%BB%9A%E5%9C%A3%E5%BE%92%E4%B8%8A%E7%BA%BF) | Ca khúc rock mới của Châu Kiệt Luân chính thức ra mắt | 867万 |
| 21 | 💻 Công nghệ | [2027年手机国补正式退出](https://www.douyin.com/search/2027%E5%B9%B4%E6%89%8B%E6%9C%BA%E5%9B%BD%E8%A1%A5%E6%AD%A3%E5%BC%8F%E9%80%80%E5%87%BA) | Trợ cấp điện thoại quốc gia năm 2027 chính thức chấm dứt | 852.8万 |
| 22 | 🔥 Trend/Khác | [看美顺与长生流幸福的泪](https://www.douyin.com/search/%E7%9C%8B%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E6%B5%81%E5%B9%B8%E7%A6%8F%E7%9A%84%E6%B3%AA) | Xem Mỹ Thuận và Trường Sinh rơi nước mắt hạnh phúc | 779.6万 |
| 23 | 🔥 Trend/Khác | [迎接更好的明天](https://www.douyin.com/search/%E8%BF%8E%E6%8E%A5%E6%9B%B4%E5%A5%BD%E7%9A%84%E6%98%8E%E5%A4%A9) | Chào đón ngày mai tốt đẹp hơn | 779.3万 |
| 24 | 🔥 Trend/Khác | [跟宝石老舅新歌一起接好运](https://www.douyin.com/search/%E8%B7%9F%E5%AE%9D%E7%9F%B3%E8%80%81%E8%88%85%E6%96%B0%E6%AD%8C%E4%B8%80%E8%B5%B7%E6%8E%A5%E5%A5%BD%E8%BF%90) | Cùng bài hát mới của Lão Cữu Bảo Thạch đón vận may | 779.1万 |
| 25 | 🔥 Trend/Khác | [CBX将不再是EXO成员](https://www.douyin.com/search/CBX%E5%B0%86%E4%B8%8D%E5%86%8D%E6%98%AFEXO%E6%88%90%E5%91%98) | CBX sẽ không còn là thành viên EXO | 776.7万 |
| 26 | 🔥 Trend/Khác | [贾冰版辣萝卜汤暖心又暖胃](https://www.douyin.com/search/%E8%B4%BE%E5%86%B0%E7%89%88%E8%BE%A3%E8%90%9D%E5%8D%9C%E6%B1%A4%E6%9A%96%E5%BF%83%E5%8F%88%E6%9A%96%E8%83%83) | Canh củ cải cay phiên bản Giả Băng ấm bụng lại ấm lòng | 776.5万 |
| 27 | 💻 Công nghệ | [AI诗人演唱会你听过吗](https://www.douyin.com/search/AI%E8%AF%97%E4%BA%BA%E6%BC%94%E5%94%B1%E4%BC%9A%E4%BD%A0%E5%90%AC%E8%BF%87%E5%90%97) | Bạn đã nghe concert của AI thi nhân chưa | 775.5万 |
| 28 | 🔥 Trend/Khác | [广西交规原来有这么多惩罚方式](https://www.douyin.com/search/%E5%B9%BF%E8%A5%BF%E4%BA%A4%E8%A7%84%E5%8E%9F%E6%9D%A5%E6%9C%89%E8%BF%99%E4%B9%88%E5%A4%9A%E6%83%A9%E7%BD%9A%E6%96%B9%E5%BC%8F) | Giao thông Quảng Tây hóa ra có nhiều hình phạt thế | 775.3万 |
| 29 | 🔥 Trend/Khác | [跨年就跳一7摇](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E5%B0%B1%E8%B7%B3%E4%B8%807%E6%91%87) | Đón giao thừa cứ nhảy điệu 1-7 lắc | 775.2万 |
| 30 | 🎬 Giải trí | [美顺与长生最快认证爆款剧集](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E6%9C%80%E5%BF%AB%E8%AE%A4%E8%AF%81%E7%88%86%E6%AC%BE%E5%89%A7%E9%9B%86) | Mỹ Thuận và Trường Sinh nhanh nhất được chứng nhận phim bùng nổ | 774.7万 |
| 31 | 🎮 Game/Anime | [影视飓风和PEL选手玩游戏](https://www.douyin.com/search/%E5%BD%B1%E8%A7%86%E9%A3%93%E9%A3%8E%E5%92%8CPEL%E9%80%89%E6%89%8B%E7%8E%A9%E6%B8%B8%E6%88%8F) | Ảnh Thị Cuồng Phong cùng tuyển thủ PEL chơi game | 774.4万 |
| 32 | 🔥 Trend/Khác | [恋爱的条件BESTie和TWS合拍](https://www.douyin.com/search/%E6%81%8B%E7%88%B1%E7%9A%84%E6%9D%A1%E4%BB%B6BESTie%E5%92%8CTWS%E5%90%88%E6%8B%8D) | Điều kiện yêu đương BESTie và TWS quay chung | 774.3万 |
| 33 | 🔥 Trend/Khác | [长生永远在为美顺准备惊喜](https://www.douyin.com/search/%E9%95%BF%E7%94%9F%E6%B0%B8%E8%BF%9C%E5%9C%A8%E4%B8%BA%E7%BE%8E%E9%A1%BA%E5%87%86%E5%A4%87%E6%83%8A%E5%96%9C) | Trường Sinh luôn chuẩn bị điều bất ngờ cho Mỹ Thuận | 773.7万 |
| 34 | 🔥 Trend/Khác | [磨出来的戒指敢不敢戴](https://www.douyin.com/search/%E7%A3%A8%E5%87%BA%E6%9D%A5%E7%9A%84%E6%88%92%E6%8C%87%E6%95%A2%E4%B8%8D%E6%95%A2%E6%88%B4) | Nhẫn mài ra dám đeo không | 773.2万 |
| 35 | 🔥 Trend/Khác | [2027的发财姿势已经想好了](https://www.douyin.com/search/2027%E7%9A%84%E5%8F%91%E8%B4%A2%E5%A7%BF%E5%8A%BF%E5%B7%B2%E7%BB%8F%E6%83%B3%E5%A5%BD%E4%BA%86) | Tư thế phát tài năm 2027 đã nghĩ xong rồi | 773.1万 |
| 36 | 🔥 Trend/Khác | [年度暧昧报告你知道得太多了](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E6%9A%A7%E6%98%A7%E6%8A%A5%E5%91%8A%E4%BD%A0%E7%9F%A5%E9%81%93%E5%BE%97%E5%A4%AA%E5%A4%9A%E4%BA%86) | Báo cáo mập mờ thường niên, bạn biết quá nhiều rồi | 772.9万 |
| 37 | 🔥 Trend/Khác | [专访成功联名喜羊羊的伟龙老板](https://www.douyin.com/search/%E4%B8%93%E8%AE%BF%E6%88%90%E5%8A%9F%E8%81%94%E5%90%8D%E5%96%9C%E7%BE%8A%E7%BE%8A%E7%9A%84%E4%BC%9F%E9%BE%99%E8%80%81%E6%9D%BF) | Phỏng vấn ông chủ Vĩ Long đã hợp tác thành công với Dê Vui Vẻ | 772.4万 |
| 38 | 🔥 Trend/Khác | [怎么会迷上你](https://www.douyin.com/search/%E6%80%8E%E4%B9%88%E4%BC%9A%E8%BF%B7%E4%B8%8A%E4%BD%A0) | Sao lại mê em được chứ | 771.9万 |
| 39 | 🔥 Trend/Khác | [我的年度满足时刻](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%BB%A1%E8%B6%B3%E6%97%B6%E5%88%BB) | Khoảnh khắc thỏa mãn thường niên của tôi | 771.3万 |
| 40 | 🔥 Trend/Khác | [冷都女神图群发](https://www.douyin.com/search/%E5%86%B7%E9%83%BD%E5%A5%B3%E7%A5%9E%E5%9B%BE%E7%BE%A4%E5%8F%91) | Nữ thần lạnh lùng gửi ảnh nhóm | 771.2万 |
| 41 | 🔥 Trend/Khác | [谁能一剁识破这鱼假动作](https://www.douyin.com/search/%E8%B0%81%E8%83%BD%E4%B8%80%E5%89%81%E8%AF%86%E7%A0%B4%E8%BF%99%E9%B1%BC%E5%81%87%E5%8A%A8%E4%BD%9C) | Ai có thể một nhát nhận ra chiêu giả của con cá này | 770.3万 |
| 42 | 🔥 Trend/Khác | [气笑了这枪真开不出来](https://www.douyin.com/search/%E6%B0%94%E7%AC%91%E4%BA%86%E8%BF%99%E6%9E%AA%E7%9C%9F%E5%BC%80%E4%B8%8D%E5%87%BA%E6%9D%A5) | Tức cười thật, khẩu súng này đúng là không bắn được | 770万 |
| 43 | 🎮 Game/Anime | [王者新英雄伏鹤教学](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E6%95%99%E5%AD%A6) | Hướng dẫn tướng mới Phục Hạc của Vương Giả | 769.8万 |
| 44 | 🔥 Trend/Khác | [沧州小炒一上桌米饭遭殃了](https://www.douyin.com/search/%E6%B2%A7%E5%B7%9E%E5%B0%8F%E7%82%92%E4%B8%80%E4%B8%8A%E6%A1%8C%E7%B1%B3%E9%A5%AD%E9%81%AD%E6%AE%83%E4%BA%86) | Món xào Cang Châu dọn lên là cơm hết bay | 769.5万 |
| 45 | 🔥 Trend/Khác | [美式Downtown Girl穿搭](https://www.douyin.com/search/%E7%BE%8E%E5%BC%8FDowntown%20Girl%E7%A9%BF%E6%90%AD) | Trang phục phong cách Downtown Girl kiểu Mỹ | 769.1万 |
| 46 | 🎮 Game/Anime | [雪中悍刀行动画故事线解析](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E6%95%85%E4%BA%8B%E7%BA%BF%E8%A7%A3%E6%9E%90) | Giải thích tuyến truyện hoạt hình Tuyết Trung Hãn Đao Hành | 769万 |
| 47 | 🔥 Trend/Khác | [小个子冬日松弛随性穿搭](https://www.douyin.com/search/%E5%B0%8F%E4%B8%AA%E5%AD%90%E5%86%AC%E6%97%A5%E6%9D%BE%E5%BC%9B%E9%9A%8F%E6%80%A7%E7%A9%BF%E6%90%AD) | Trang phục mùa đông thoải mái phóng khoáng cho người nhỏ con | 769万 |
| 48 | 🔥 Trend/Khác | [杨雨光在线批作业](https://www.douyin.com/search/%E6%9D%A8%E9%9B%A8%E5%85%89%E5%9C%A8%E7%BA%BF%E6%89%B9%E4%BD%9C%E4%B8%9A) | Dương Vũ Quang chấm bài trực tuyến | 768.9万 |
| 49 | 🔥 Trend/Khác | [虞书欣在今天好好吃好开心](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%9C%A8%E4%BB%8A%E5%A4%A9%E5%A5%BD%E5%A5%BD%E5%90%83%E5%A5%BD%E5%BC%80%E5%BF%83) | Ngu Thư Hân hôm nay ăn ngon thật vui | 767.9万 |

## Độ hot cao nhất trong ngày

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | ⚽ Thể thao | [浓眉加盟勇士](https://www.douyin.com/search/%E6%B5%93%E7%9C%89%E5%8A%A0%E7%9B%9F%E5%8B%87%E5%A3%AB) | Nhưng Mày Gia Nhập Warriors | 1205万 |
| 2 | 📰 Thời sự | [副部级“老虎”倪强被判死缓](https://www.douyin.com/search/%E5%89%AF%E9%83%A8%E7%BA%A7%E2%80%9C%E8%80%81%E8%99%8E%E2%80%9D%E5%80%AA%E5%BC%BA%E8%A2%AB%E5%88%A4%E6%AD%BB%E7%BC%93) | Hổ tham nhũng cấp Phó bộ Nghê Cường bị tuyên án tử hình treo | 1162.9万 |
| 3 | 📰 Thời sự | [普京确认俄导弹误入芬兰](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E7%A1%AE%E8%AE%A4%E4%BF%84%E5%AF%BC%E5%BC%B9%E8%AF%AF%E5%85%A5%E8%8A%AC%E5%85%B0) | Putin xác nhận tên lửa Nga lạc vào Phần Lan | 1140.2万 |
| 4 | 🔥 Trend/Khác | [过年气氛组炒货已就位](https://www.douyin.com/search/%E8%BF%87%E5%B9%B4%E6%B0%94%E6%B0%9B%E7%BB%84%E7%82%92%E8%B4%A7%E5%B7%B2%E5%B0%B1%E4%BD%8D) | Nhóm không khí Tết đã sẵn sàng hàng rang | 1134.9万 |
| 5 | 🔥 Trend/Khác | [节前消费市场热起来了](https://www.douyin.com/search/%E8%8A%82%E5%89%8D%E6%B6%88%E8%B4%B9%E5%B8%82%E5%9C%BA%E7%83%AD%E8%B5%B7%E6%9D%A5%E4%BA%86) | Thị trường tiêu dùng trước Tết nóng lên rồi | 1134.3万 |
| 6 | 🔥 Trend/Khác | [小蛋糕才是糕手跨年硬通货](https://www.douyin.com/search/%E5%B0%8F%E8%9B%8B%E7%B3%95%E6%89%8D%E6%98%AF%E7%B3%95%E6%89%8B%E8%B7%A8%E5%B9%B4%E7%A1%AC%E9%80%9A%E8%B4%A7) | Bánh kem nhỏ mới là hàng cứng đón giao thừa | 1133.4万 |
| 7 | 🔥 Trend/Khác | [我国财政金融促内需组合拳来了](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E8%B4%A2%E6%94%BF%E9%87%91%E8%9E%8D%E4%BF%83%E5%86%85%E9%9C%80%E7%BB%84%E5%90%88%E6%8B%B3%E6%9D%A5%E4%BA%86) | Chính sách tài chính tiền tệ kích cầu nội địa của Trung Quốc đã đến | 1126.3万 |
| 8 | 🔥 Trend/Khác | [明年哪些消费能享“国补”](https://www.douyin.com/search/%E6%98%8E%E5%B9%B4%E5%93%AA%E4%BA%9B%E6%B6%88%E8%B4%B9%E8%83%BD%E4%BA%AB%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D) | Năm sau những khoản tiêu dùng nào được hưởng trợ cấp quốc gia | 1120.8万 |
| 9 | ⚽ Thể thao | [追梦结束14年勇士生涯](https://www.douyin.com/search/%E8%BF%BD%E6%A2%A6%E7%BB%93%E6%9D%9F14%E5%B9%B4%E5%8B%87%E5%A3%AB%E7%94%9F%E6%B6%AF) | Draymond kết thúc 14 năm sự nghiệp ở Warriors | 1120.2万 |
| 10 | 🔥 Trend/Khác | [年末将至请健康请幸福请顺利](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E5%B0%86%E8%87%B3%E8%AF%B7%E5%81%A5%E5%BA%B7%E8%AF%B7%E5%B9%B8%E7%A6%8F%E8%AF%B7%E9%A1%BA%E5%88%A9) | Cuối năm đến rồi, chúc khỏe mạnh, hạnh phúc, thuận lợi | 1108.1万 |
| 11 | 🔥 Trend/Khác | [2026不扫兴2027更尽兴](https://www.douyin.com/search/2026%E4%B8%8D%E6%89%AB%E5%85%B42027%E6%9B%B4%E5%B0%BD%E5%85%B4) | 2026 không cụt hứng, 2027 càng vui trọn vẹn | 1075.9万 |
| 12 | 📰 Thời sự | [洪磊任外交部副部长](https://www.douyin.com/search/%E6%B4%AA%E7%A3%8A%E4%BB%BB%E5%A4%96%E4%BA%A4%E9%83%A8%E5%89%AF%E9%83%A8%E9%95%BF) | Hồng Lôi nhậm chức Thứ trưởng Bộ Ngoại giao | 1053.1万 |
| 13 | 🔥 Trend/Khác | [古巴驻华大使感谢中方支持](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E9%A9%BB%E5%8D%8E%E5%A4%A7%E4%BD%BF%E6%84%9F%E8%B0%A2%E4%B8%AD%E6%96%B9%E6%94%AF%E6%8C%81) | Đại sứ Cuba tại Trung Quốc cảm ơn sự ủng hộ của Trung Quốc | 1051万 |
| 14 | 💻 Công nghệ | [AI诗人演唱会你听过吗](https://www.douyin.com/search/AI%E8%AF%97%E4%BA%BA%E6%BC%94%E5%94%B1%E4%BC%9A%E4%BD%A0%E5%90%AC%E8%BF%87%E5%90%97) | Bạn đã nghe concert của AI thi nhân chưa | 943.4万 |
| 15 | ⚽ Thể thao | [运动员年度总结时间到](https://www.douyin.com/search/%E8%BF%90%E5%8A%A8%E5%91%98%E5%B9%B4%E5%BA%A6%E6%80%BB%E7%BB%93%E6%97%B6%E9%97%B4%E5%88%B0) | Đã đến giờ tổng kết năm của vận động viên | 942.9万 |
| 16 | 🔥 Trend/Khác | [人类是由大辣椒进化而来的](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E6%98%AF%E7%94%B1%E5%A4%A7%E8%BE%A3%E6%A4%92%E8%BF%9B%E5%8C%96%E8%80%8C%E6%9D%A5%E7%9A%84) | Loài người tiến hóa từ ớt khổng lồ | 938.8万 |
| 17 | 🔥 Trend/Khác | [和马思纯一起friendtrip](https://www.douyin.com/search/%E5%92%8C%E9%A9%AC%E6%80%9D%E7%BA%AF%E4%B8%80%E8%B5%B7friendtrip) | Cùng Mã Tư Thuần đi friendtrip | 935.4万 |
| 18 | 🎮 Game/Anime | [火影创作者年会太有活了](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%88%9B%E4%BD%9C%E8%80%85%E5%B9%B4%E4%BC%9A%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) | Hội nghị thường niên nhà sáng tạo Naruto quá sôi động | 934.4万 |
| 19 | ⚽ Thể thao | [湖人主场大胜火箭](https://www.douyin.com/search/%E6%B9%96%E4%BA%BA%E4%B8%BB%E5%9C%BA%E5%A4%A7%E8%83%9C%E7%81%AB%E7%AE%AD) | Lakers thắng đậm Rockets trên sân nhà | 933.9万 |
| 20 | 🔥 Trend/Khác | [后来就2027了](https://www.douyin.com/search/%E5%90%8E%E6%9D%A5%E5%B0%B12027%E4%BA%86) | Rồi thế là đến 2027 | 927.9万 |
| 21 | 🔥 Trend/Khác | [福建省纪委原书记魏晓奎被查](https://www.douyin.com/search/%E7%A6%8F%E5%BB%BA%E7%9C%81%E7%BA%AA%E5%A7%94%E5%8E%9F%E4%B9%A6%E8%AE%B0%E9%AD%8F%E6%99%93%E5%A5%8E%E8%A2%AB%E6%9F%A5) | Nguyên Bí thư Ủy ban Kiểm kỷ tỉnh Phúc Kiến Ngụy Hiểu Khuê bị điều tra | 927.1万 |
| 22 | 🔥 Trend/Khác | [长生永远在为美顺准备惊喜](https://www.douyin.com/search/%E9%95%BF%E7%94%9F%E6%B0%B8%E8%BF%9C%E5%9C%A8%E4%B8%BA%E7%BE%8E%E9%A1%BA%E5%87%86%E5%A4%87%E6%83%8A%E5%96%9C) | Trường Sinh luôn chuẩn bị điều bất ngờ cho Mỹ Thuận | 926.8万 |
| 23 | 🎮 Game/Anime | [愤怒的小鸟游戏上线](https://www.douyin.com/search/%E6%84%A4%E6%80%92%E7%9A%84%E5%B0%8F%E9%B8%9F%E6%B8%B8%E6%88%8F%E4%B8%8A%E7%BA%BF) | Game Angry Birds chính thức ra mắt | 915.8万 |
| 24 | 📰 Thời sự | [详解2027年“国补”政策](https://www.douyin.com/search/%E8%AF%A6%E8%A7%A32027%E5%B9%B4%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D%E6%94%BF%E7%AD%96) | Giải thích chi tiết chính sách trợ cấp quốc gia năm 2027 | 904.4万 |
| 25 | 🔥 Trend/Khác | [下周的事我们明年再聊](https://www.douyin.com/search/%E4%B8%8B%E5%91%A8%E7%9A%84%E4%BA%8B%E6%88%91%E4%BB%AC%E6%98%8E%E5%B9%B4%E5%86%8D%E8%81%8A) | Chuyện tuần sau sang năm mình bàn tiếp | 898.7万 |
| 26 | 🔥 Trend/Khác | [看美顺与长生流幸福的泪](https://www.douyin.com/search/%E7%9C%8B%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E6%B5%81%E5%B9%B8%E7%A6%8F%E7%9A%84%E6%B3%AA) | Xem Mỹ Thuận và Trường Sinh rơi nước mắt hạnh phúc | 897.9万 |
| 27 | 🎬 Giải trí | [2027春晚分会场官宣](https://www.douyin.com/search/2027%E6%98%A5%E6%99%9A%E5%88%86%E4%BC%9A%E5%9C%BA%E5%AE%98%E5%AE%A3) | Công bố địa điểm phân hội Gala Tết 2027 | 896.8万 |
| 28 | 🔥 Trend/Khác | [我的2026再见啦](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%86%8D%E8%A7%81%E5%95%A6) | Tạm biệt năm 2026 của tôi | 885万 |
| 29 | 🔥 Trend/Khác | [展示我的跨年穿搭](https://www.douyin.com/search/%E5%B1%95%E7%A4%BA%E6%88%91%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) | Khoe trang phục đón giao thừa của tôi | 883.3万 |
| 30 | ⚽ Thể thao | [C罗呼吁各国领袖停止战争](https://www.douyin.com/search/C%E7%BD%97%E5%91%BC%E5%90%81%E5%90%84%E5%9B%BD%E9%A2%86%E8%A2%96%E5%81%9C%E6%AD%A2%E6%88%98%E4%BA%89) | Ronaldo kêu gọi các nhà lãnh đạo thế giới ngừng chiến tranh | 878.7万 |
| 31 | 🔥 Trend/Khác | [广西交规原来有这么多惩罚方式](https://www.douyin.com/search/%E5%B9%BF%E8%A5%BF%E4%BA%A4%E8%A7%84%E5%8E%9F%E6%9D%A5%E6%9C%89%E8%BF%99%E4%B9%88%E5%A4%9A%E6%83%A9%E7%BD%9A%E6%96%B9%E5%BC%8F) | Giao thông Quảng Tây hóa ra có nhiều hình phạt thế | 876.3万 |
| 32 | 🔥 Trend/Khác | [心中之城的2026年终总结](https://www.douyin.com/search/%E5%BF%83%E4%B8%AD%E4%B9%8B%E5%9F%8E%E7%9A%842026%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm 2026 của Thành phố trong tim | 871.2万 |
| 33 | 🔥 Trend/Khác | [周杰伦新歌摇滚圣徒上线](https://www.douyin.com/search/%E5%91%A8%E6%9D%B0%E4%BC%A6%E6%96%B0%E6%AD%8C%E6%91%87%E6%BB%9A%E5%9C%A3%E5%BE%92%E4%B8%8A%E7%BA%BF) | Ca khúc rock mới của Châu Kiệt Luân chính thức ra mắt | 867万 |
| 34 | 💻 Công nghệ | [2027年手机国补正式退出](https://www.douyin.com/search/2027%E5%B9%B4%E6%89%8B%E6%9C%BA%E5%9B%BD%E8%A1%A5%E6%AD%A3%E5%BC%8F%E9%80%80%E5%87%BA) | Trợ cấp điện thoại quốc gia năm 2027 chính thức chấm dứt | 852.8万 |
| 35 | 🔥 Trend/Khác | [总结一下我的年度旅游穿搭](https://www.douyin.com/search/%E6%80%BB%E7%BB%93%E4%B8%80%E4%B8%8B%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%97%85%E6%B8%B8%E7%A9%BF%E6%90%AD) | Tổng kết trang phục du lịch trong năm của tôi | 839万 |
| 36 | 🔥 Trend/Khác | [做我的猫转场挑战](https://www.douyin.com/search/%E5%81%9A%E6%88%91%E7%9A%84%E7%8C%AB%E8%BD%AC%E5%9C%BA%E6%8C%91%E6%88%98) | Thử thách chuyển cảnh làm mèo của tôi | 796.5万 |
| 37 | 💻 Công nghệ | [一口气看懂2026AI发展](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E7%9C%8B%E6%87%822026AI%E5%8F%91%E5%B1%95) | Một hơi hiểu rõ phát triển AI năm 2026 | 781.6万 |
| 38 | 🔥 Trend/Khác | [磨出来的戒指敢不敢戴](https://www.douyin.com/search/%E7%A3%A8%E5%87%BA%E6%9D%A5%E7%9A%84%E6%88%92%E6%8C%87%E6%95%A2%E4%B8%8D%E6%95%A2%E6%88%B4) | Nhẫn mài ra dám đeo không | 781.4万 |
| 39 | 🔥 Trend/Khác | [虞书欣在今天好好吃好开心](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%9C%A8%E4%BB%8A%E5%A4%A9%E5%A5%BD%E5%A5%BD%E5%90%83%E5%A5%BD%E5%BC%80%E5%BF%83) | Ngu Thư Hân hôm nay ăn ngon thật vui | 780.1万 |
| 40 | 🔥 Trend/Khác | [迎接更好的明天](https://www.douyin.com/search/%E8%BF%8E%E6%8E%A5%E6%9B%B4%E5%A5%BD%E7%9A%84%E6%98%8E%E5%A4%A9) | Chào đón ngày mai tốt đẹp hơn | 779.3万 |
| 41 | 🔥 Trend/Khác | [跟宝石老舅新歌一起接好运](https://www.douyin.com/search/%E8%B7%9F%E5%AE%9D%E7%9F%B3%E8%80%81%E8%88%85%E6%96%B0%E6%AD%8C%E4%B8%80%E8%B5%B7%E6%8E%A5%E5%A5%BD%E8%BF%90) | Cùng bài hát mới của Lão Cữu Bảo Thạch đón vận may | 779.1万 |
| 42 | 🔥 Trend/Khác | [CBX将不再是EXO成员](https://www.douyin.com/search/CBX%E5%B0%86%E4%B8%8D%E5%86%8D%E6%98%AFEXO%E6%88%90%E5%91%98) | CBX sẽ không còn là thành viên EXO | 776.7万 |
| 43 | 🔥 Trend/Khác | [贾冰版辣萝卜汤暖心又暖胃](https://www.douyin.com/search/%E8%B4%BE%E5%86%B0%E7%89%88%E8%BE%A3%E8%90%9D%E5%8D%9C%E6%B1%A4%E6%9A%96%E5%BF%83%E5%8F%88%E6%9A%96%E8%83%83) | Canh củ cải cay phiên bản Giả Băng ấm bụng lại ấm lòng | 776.5万 |
| 44 | 🎮 Game/Anime | [王者新赛季法师版天衡剑玩法](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E8%B5%9B%E5%AD%A3%E6%B3%95%E5%B8%88%E7%89%88%E5%A4%A9%E8%A1%A1%E5%89%91%E7%8E%A9%E6%B3%95) | Lối chơi Thiên Hành Kiếm phiên bản pháp sư mùa mới Vương Giả | 776.2万 |
| 45 | 🔥 Trend/Khác | [展博 我也有勇气跳过很多东西了](https://www.douyin.com/search/%E5%B1%95%E5%8D%9A%20%E6%88%91%E4%B9%9F%E6%9C%89%E5%8B%87%E6%B0%94%E8%B7%B3%E8%BF%87%E5%BE%88%E5%A4%9A%E4%B8%9C%E8%A5%BF%E4%BA%86) | Triển Bác, em cũng có dũng khí bỏ qua nhiều thứ rồi | 775.3万 |
| 46 | 🔥 Trend/Khác | [跨年专属美味请趁热签收](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E4%B8%93%E5%B1%9E%E7%BE%8E%E5%91%B3%E8%AF%B7%E8%B6%81%E7%83%AD%E7%AD%BE%E6%94%B6) | Món ngon độc quyền đón giao thừa nhận ngay khi còn nóng | 775.3万 |
| 47 | 🎬 Giải trí | [美顺与长生最快认证爆款剧集](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E6%9C%80%E5%BF%AB%E8%AE%A4%E8%AF%81%E7%88%86%E6%AC%BE%E5%89%A7%E9%9B%86) | Mỹ Thuận và Trường Sinh nhanh nhất được chứng nhận phim bùng nổ | 775.2万 |
| 48 | 🔥 Trend/Khác | [跨年就跳一7摇](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E5%B0%B1%E8%B7%B3%E4%B8%807%E6%91%87) | Đón giao thừa cứ nhảy điệu 1-7 lắc | 775.2万 |
| 49 | 🔥 Trend/Khác | [孙亚洲为体面气哭冯一骊](https://www.douyin.com/search/%E5%AD%99%E4%BA%9A%E6%B4%B2%E4%B8%BA%E4%BD%93%E9%9D%A2%E6%B0%94%E5%93%AD%E5%86%AF%E4%B8%80%E9%AA%8A) | Tôn Á Châu vì thể diện làm Phùng Nhất Ly khóc | 775.1万 |
| 50 | 🔥 Trend/Khác | [吃上懒羊羊同款青草蛋糕](https://www.douyin.com/search/%E5%90%83%E4%B8%8A%E6%87%92%E7%BE%8A%E7%BE%8A%E5%90%8C%E6%AC%BE%E9%9D%92%E8%8D%89%E8%9B%8B%E7%B3%95) | Ăn được bánh cỏ xanh cùng kiểu Lười Dê Dê | 775万 |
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
