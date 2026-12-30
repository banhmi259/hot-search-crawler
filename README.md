# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> Cập nhật: **2026-12-31 02:05** (giờ Bắc Kinh)

## Bảng lúc quét

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | 🔥 Trend/Khác | [总台央视跨年晚会来了](https://www.douyin.com/search/%E6%80%BB%E5%8F%B0%E5%A4%AE%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%99%9A%E4%BC%9A%E6%9D%A5%E4%BA%86) | Đêm giao thừa CCTV Trung Quốc đã đến | 1127.3万 |
| 2 | ⚽ Thể thao | [浓眉加盟勇士](https://www.douyin.com/search/%E6%B5%93%E7%9C%89%E5%8A%A0%E7%9B%9F%E5%8B%87%E5%A3%AB) | Anthony Davis gia nhập Warriors | 1120.6万 |
| 3 | 🔥 Trend/Khác | [明年“国补”继续](https://www.douyin.com/search/%E6%98%8E%E5%B9%B4%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D%E7%BB%A7%E7%BB%AD) | Năm sau 'trợ cấp quốc gia' tiếp tục | 1115.2万 |
| 4 | 🔥 Trend/Khác | [后来就2027了](https://www.douyin.com/search/%E5%90%8E%E6%9D%A5%E5%B0%B12027%E4%BA%86) | Rồi sau đó là năm 2027 | 1113万 |
| 5 | ⚽ Thể thao | [追梦结束14年勇士生涯](https://www.douyin.com/search/%E8%BF%BD%E6%A2%A6%E7%BB%93%E6%9D%9F14%E5%B9%B4%E5%8B%87%E5%A3%AB%E7%94%9F%E6%B6%AF) | Giấc mơ kết thúc, 14 năm sự nghiệp Warriors | 1054.6万 |
| 6 | 🔥 Trend/Khác | [展示我的跨年穿搭](https://www.douyin.com/search/%E5%B1%95%E7%A4%BA%E6%88%91%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) | Khoe trang phục giao thừa của tôi | 1054.6万 |
| 7 | 🔥 Trend/Khác | [2027KPL春季赛开战](https://www.douyin.com/search/2027KPL%E6%98%A5%E5%AD%A3%E8%B5%9B%E5%BC%80%E6%88%98) | KPL mùa xuân 2027 khai chiến | 943.2万 |
| 8 | 🔥 Trend/Khác | [古巴驻华大使感谢中方支持](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E9%A9%BB%E5%8D%8E%E5%A4%A7%E4%BD%BF%E6%84%9F%E8%B0%A2%E4%B8%AD%E6%96%B9%E6%94%AF%E6%8C%81) | Đại sứ Cuba tại Trung Quốc cảm ơn sự ủng hộ của Trung Quốc | 941万 |
| 9 | 🔥 Trend/Khác | [原来跨年许愿真的有用](https://www.douyin.com/search/%E5%8E%9F%E6%9D%A5%E8%B7%A8%E5%B9%B4%E8%AE%B8%E6%84%BF%E7%9C%9F%E7%9A%84%E6%9C%89%E7%94%A8) | Hóa ra ước nguyện giao thừa thật sự linh nghiệm | 935.4万 |
| 10 | 🔥 Trend/Khác | [年末将至请健康请幸福请顺利](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E5%B0%86%E8%87%B3%E8%AF%B7%E5%81%A5%E5%BA%B7%E8%AF%B7%E5%B9%B8%E7%A6%8F%E8%AF%B7%E9%A1%BA%E5%88%A9) | Cuối năm sắp tới, chúc sức khỏe, hạnh phúc và suôn sẻ | 933.5万 |
| 11 | 🔥 Trend/Khác | [我的年度满足时刻](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%BB%A1%E8%B6%B3%E6%97%B6%E5%88%BB) | Khoảnh khắc thỏa mãn trong năm của tôi | 925.1万 |
| 12 | 🔥 Trend/Khác | [听永乐大钟108响迎新年](https://www.douyin.com/search/%E5%90%AC%E6%B0%B8%E4%B9%90%E5%A4%A7%E9%92%9F108%E5%93%8D%E8%BF%8E%E6%96%B0%E5%B9%B4) | Nghe chuông Vĩnh Lạc 108 tiếng đón năm mới | 918.6万 |
| 13 | 🔥 Trend/Khác | [湖南耒阳供水注入有害物质系谣言](https://www.douyin.com/search/%E6%B9%96%E5%8D%97%E8%80%92%E9%98%B3%E4%BE%9B%E6%B0%B4%E6%B3%A8%E5%85%A5%E6%9C%89%E5%AE%B3%E7%89%A9%E8%B4%A8%E7%B3%BB%E8%B0%A3%E8%A8%80) | Tin đồn nước sinh hoạt ở Lôi Dương, Hồ Nam bị nhiễm chất độc là tin giả | 918.4万 |
| 14 | 🔥 Trend/Khác | [再见2026你好2027](https://www.douyin.com/search/%E5%86%8D%E8%A7%812026%E4%BD%A0%E5%A5%BD2027) | Tạm biệt 2026, xin chào 2027 | 918.1万 |
| 15 | 🎮 Game/Anime | [愤怒的小鸟游戏上线](https://www.douyin.com/search/%E6%84%A4%E6%80%92%E7%9A%84%E5%B0%8F%E9%B8%9F%E6%B8%B8%E6%88%8F%E4%B8%8A%E7%BA%BF) | Game Angry Birds ra mắt | 917.9万 |
| 16 | 🔥 Trend/Khác | [生成你的专属食物网名](https://www.douyin.com/search/%E7%94%9F%E6%88%90%E4%BD%A0%E7%9A%84%E4%B8%93%E5%B1%9E%E9%A3%9F%E7%89%A9%E7%BD%91%E5%90%8D) | Tạo biệt danh món ăn độc quyền của bạn | 916.5万 |
| 17 | 🔥 Trend/Khác | [人类是由大辣椒进化而来的](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E6%98%AF%E7%94%B1%E5%A4%A7%E8%BE%A3%E6%A4%92%E8%BF%9B%E5%8C%96%E8%80%8C%E6%9D%A5%E7%9A%84) | Loài người tiến hóa từ quả ớt lớn | 887.6万 |
| 18 | 🔥 Trend/Khác | [小蛋糕才是糕手跨年硬通货](https://www.douyin.com/search/%E5%B0%8F%E8%9B%8B%E7%B3%95%E6%89%8D%E6%98%AF%E7%B3%95%E6%89%8B%E8%B7%A8%E5%B9%B4%E7%A1%AC%E9%80%9A%E8%B4%A7) | Bánh kem nhỏ mới là món hot trong dịp giao thừa | 863.8万 |
| 19 | 🔥 Trend/Khác | [我的2026再见啦](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%86%8D%E8%A7%81%E5%95%A6) | Tạm biệt năm 2026 của tôi | 826.3万 |
| 20 | 🔥 Trend/Khác | [吃上懒羊羊同款青草蛋糕](https://www.douyin.com/search/%E5%90%83%E4%B8%8A%E6%87%92%E7%BE%8A%E7%BE%8A%E5%90%8C%E6%AC%BE%E9%9D%92%E8%8D%89%E8%9B%8B%E7%B3%95) | Thưởng thức bánh kem cỏ giống Lười Biếng | 823.5万 |
| 21 | 🔥 Trend/Khác | [晒出我的年度好衣服](https://www.douyin.com/search/%E6%99%92%E5%87%BA%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A5%BD%E8%A1%A3%E6%9C%8D) | Khoe trang phục đẹp nhất năm của tôi | 820.4万 |
| 22 | 🔥 Trend/Khác | [吴克群黄毛回村过年发红包](https://www.douyin.com/search/%E5%90%B4%E5%85%8B%E7%BE%A4%E9%BB%84%E6%AF%9B%E5%9B%9E%E6%9D%91%E8%BF%87%E5%B9%B4%E5%8F%91%E7%BA%A2%E5%8C%85) | Ngô Khắc Quần tóc vàng về quê ăn Tết phát lì xì | 814.2万 |
| 23 | 🔥 Trend/Khác | [2026年度回忆录](https://www.douyin.com/search/2026%E5%B9%B4%E5%BA%A6%E5%9B%9E%E5%BF%86%E5%BD%95) | Hồi ký năm 2026 | 786.1万 |
| 24 | 🔥 Trend/Khác | [跨年的烟火绽放天空](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E7%9A%84%E7%83%9F%E7%81%AB%E7%BB%BD%E6%94%BE%E5%A4%A9%E7%A9%BA) | Pháo hoa giao thừa rực sáng bầu trời | 784.4万 |
| 25 | 🔥 Trend/Khác | [人脉哥吴伯滔byebye2026来了](https://www.douyin.com/search/%E4%BA%BA%E8%84%89%E5%93%A5%E5%90%B4%E4%BC%AF%E6%BB%94byebye2026%E6%9D%A5%E4%BA%86) | Ông trùm quan hệ Ngô Bá Thao, tạm biệt 2026 đã đến | 783.8万 |
| 26 | 🔥 Trend/Khác | [一口气听完2026热门歌曲](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E5%90%AC%E5%AE%8C2026%E7%83%AD%E9%97%A8%E6%AD%8C%E6%9B%B2) | Nghe liền một hơi các ca khúc hot năm 2026 | 779.1万 |
| 27 | 🔥 Trend/Khác | [虞书欣在今天好好吃好开心](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%9C%A8%E4%BB%8A%E5%A4%A9%E5%A5%BD%E5%A5%BD%E5%90%83%E5%A5%BD%E5%BC%80%E5%BF%83) | Ngu Thư Hân hôm nay ăn ngon thật vui | 778.9万 |
| 28 | 🔥 Trend/Khác | [过年气氛组炒货已就位](https://www.douyin.com/search/%E8%BF%87%E5%B9%B4%E6%B0%94%E6%B0%9B%E7%BB%84%E7%82%92%E8%B4%A7%E5%B7%B2%E5%B0%B1%E4%BD%8D) | Nhóm không khí Tết, hạt rang đã sẵn sàng | 777.3万 |
| 29 | 🎮 Game/Anime | [雪中动画老黄六千里绝唱](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E8%80%81%E9%BB%84%E5%85%AD%E5%8D%83%E9%87%8C%E7%BB%9D%E5%94%B1) | Hoàng Lục trong Tuyết Trung Hãn Đao Hành, tuyệt xướng ngàn dặm | 776.1万 |
| 30 | 🔥 Trend/Khác | [美顺与长生好立体的群像](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%A5%BD%E7%AB%8B%E4%BD%93%E7%9A%84%E7%BE%A4%E5%83%8F) | Mỹ Thuận và Trường Sinh, chân dung nhóm đầy sống động | 775.6万 |
| 31 | 🔥 Trend/Khác | [新英雄伏鹤究竟强不强](https://www.douyin.com/search/%E6%96%B0%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E7%A9%B6%E7%AB%9F%E5%BC%BA%E4%B8%8D%E5%BC%BA) | Tân anh hùng Phục Hạc rốt cuộc mạnh không? | 773.8万 |
| 32 | 🔥 Trend/Khác | [展博 我也有勇气跳过很多东西了](https://www.douyin.com/search/%E5%B1%95%E5%8D%9A%20%E6%88%91%E4%B9%9F%E6%9C%89%E5%8B%87%E6%B0%94%E8%B7%B3%E8%BF%87%E5%BE%88%E5%A4%9A%E4%B8%9C%E8%A5%BF%E4%BA%86) | Triển Bác: Tôi cũng có dũng khí bỏ qua nhiều thứ rồi | 773.7万 |
| 33 | 🔥 Trend/Khác | [舒畅的年度穿搭傻妞返场](https://www.douyin.com/search/%E8%88%92%E7%95%85%E7%9A%84%E5%B9%B4%E5%BA%A6%E7%A9%BF%E6%90%AD%E5%82%BB%E5%A6%9E%E8%BF%94%E5%9C%BA) | Thư Sướng thời trang năm nay, Ngốc Nữ trở lại | 773.6万 |
| 34 | 🔥 Trend/Khác | [是唱歌还是演小品我自有分辨](https://www.douyin.com/search/%E6%98%AF%E5%94%B1%E6%AD%8C%E8%BF%98%E6%98%AF%E6%BC%94%E5%B0%8F%E5%93%81%E6%88%91%E8%87%AA%E6%9C%89%E5%88%86%E8%BE%A8) | Là hát hay diễn tiểu phẩm tôi tự phân biệt được | 773.5万 |
| 35 | 🔥 Trend/Khác | [心中之城的2026年终总结](https://www.douyin.com/search/%E5%BF%83%E4%B8%AD%E4%B9%8B%E5%9F%8E%E7%9A%842026%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm 2026 của Thành Phố Trong Tim | 773.1万 |
| 36 | 🔥 Trend/Khác | [贾冰版辣萝卜汤暖心又暖胃](https://www.douyin.com/search/%E8%B4%BE%E5%86%B0%E7%89%88%E8%BE%A3%E8%90%9D%E5%8D%9C%E6%B1%A4%E6%9A%96%E5%BF%83%E5%8F%88%E6%9A%96%E8%83%83) | Canh củ cải cay phiên bản Giả Băng ấm lòng ấm dạ | 773万 |
| 37 | 🔥 Trend/Khác | [年度暧昧报告你知道得太多了](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E6%9A%A7%E6%98%A7%E6%8A%A5%E5%91%8A%E4%BD%A0%E7%9F%A5%E9%81%93%E5%BE%97%E5%A4%AA%E5%A4%9A%E4%BA%86) | Báo cáo mập mờ năm nay, bạn biết quá nhiều rồi | 772.8万 |
| 38 | 🔥 Trend/Khác | [黄子韬徐艺洋终于跳Beggar了](https://www.douyin.com/search/%E9%BB%84%E5%AD%90%E9%9F%AC%E5%BE%90%E8%89%BA%E6%B4%8B%E7%BB%88%E4%BA%8E%E8%B7%B3Beggar%E4%BA%86) | Hoàng Tử Thao và Từ Nghệ Dương cuối cùng cũng nhảy Beggar | 772.8万 |
| 39 | 🎮 Game/Anime | [影视飓风和PEL选手玩游戏](https://www.douyin.com/search/%E5%BD%B1%E8%A7%86%E9%A3%93%E9%A3%8E%E5%92%8CPEL%E9%80%89%E6%89%8B%E7%8E%A9%E6%B8%B8%E6%88%8F) | Ảnh Thị Cương Phong chơi game với tuyển thủ PEL | 772.6万 |
| 40 | 💻 Công nghệ | [交换一张AI新年壁纸](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E4%B8%80%E5%BC%A0AI%E6%96%B0%E5%B9%B4%E5%A3%81%E7%BA%B8) | Trao đổi một hình nền AI năm mới | 772.2万 |
| 41 | 🎮 Game/Anime | [火影阳之力鸣人跑起来吧](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E9%98%B3%E4%B9%8B%E5%8A%9B%E9%B8%A3%E4%BA%BA%E8%B7%91%E8%B5%B7%E6%9D%A5%E5%90%A7) | Naruto Dương Lực chạy lên nào | 772.1万 |
| 42 | 🔥 Trend/Khác | [年度视监报告谁急着解释](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E8%A7%86%E7%9B%91%E6%8A%A5%E5%91%8A%E8%B0%81%E6%80%A5%E7%9D%80%E8%A7%A3%E9%87%8A) | Báo cáo theo dõi năm nay, ai vội vàng giải thích | 772.1万 |
| 43 | 🔥 Trend/Khác | [冷都女神图群发](https://www.douyin.com/search/%E5%86%B7%E9%83%BD%E5%A5%B3%E7%A5%9E%E5%9B%BE%E7%BE%A4%E5%8F%91) | Nữ thần lạnh lùng gửi ảnh nhóm | 772万 |
| 44 | 🎮 Game/Anime | [火影创作者年会太有活了](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%88%9B%E4%BD%9C%E8%80%85%E5%B9%B4%E4%BC%9A%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) | Tiệc thường niên nhà sáng tạo Naruto quá đỉnh | 771.8万 |
| 45 | 🔥 Trend/Khác | [谁能一剁识破这鱼假动作](https://www.douyin.com/search/%E8%B0%81%E8%83%BD%E4%B8%80%E5%89%81%E8%AF%86%E7%A0%B4%E8%BF%99%E9%B1%BC%E5%81%87%E5%8A%A8%E4%BD%9C) | Ai có thể nhận ra động tác giả của con cá này | 771.8万 |
| 46 | 🔥 Trend/Khác | [美式Downtown Girl穿搭](https://www.douyin.com/search/%E7%BE%8E%E5%BC%8FDowntown%20Girl%E7%A9%BF%E6%90%AD) | Trang phục Downtown Girl kiểu Mỹ | 770.8万 |
| 47 | 🎮 Game/Anime | [王者新英雄伏鹤教学](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E6%95%99%E5%AD%A6) | Hướng dẫn chơi tân anh hùng Phục Hạc trong Vương Giả | 770.6万 |
| 48 | 🔥 Trend/Khác | [沧州小炒一上桌米饭遭殃了](https://www.douyin.com/search/%E6%B2%A7%E5%B7%9E%E5%B0%8F%E7%82%92%E4%B8%80%E4%B8%8A%E6%A1%8C%E7%B1%B3%E9%A5%AD%E9%81%AD%E6%AE%83%E4%BA%86) | Món xào Thương Châu lên bàn, cơm gặp họa | 770.6万 |
| 49 | 🎮 Game/Anime | [雪中悍刀行动画故事线解析](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E6%95%85%E4%BA%8B%E7%BA%BF%E8%A7%A3%E6%9E%90) | Phân tích cốt truyện hoạt hình Tuyết Trung Hãn Đao Hành | 770.4万 |
| 50 | 🔥 Trend/Khác | [淡人专属的韩系松弛感穿搭](https://www.douyin.com/search/%E6%B7%A1%E4%BA%BA%E4%B8%93%E5%B1%9E%E7%9A%84%E9%9F%A9%E7%B3%BB%E6%9D%BE%E5%BC%9B%E6%84%9F%E7%A9%BF%E6%90%AD) | Trang phục Hàn Quốc phong cách thư giãn cho người điềm đạm | 770.3万 |

## Độ hot cao nhất trong ngày

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | 🔥 Trend/Khác | [总台央视跨年晚会来了](https://www.douyin.com/search/%E6%80%BB%E5%8F%B0%E5%A4%AE%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%99%9A%E4%BC%9A%E6%9D%A5%E4%BA%86) | Đêm giao thừa CCTV Trung Quốc đã đến | 1127.3万 |
| 2 | ⚽ Thể thao | [浓眉加盟勇士](https://www.douyin.com/search/%E6%B5%93%E7%9C%89%E5%8A%A0%E7%9B%9F%E5%8B%87%E5%A3%AB) | Anthony Davis gia nhập Warriors | 1120.6万 |
| 3 | 🔥 Trend/Khác | [明年“国补”继续](https://www.douyin.com/search/%E6%98%8E%E5%B9%B4%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D%E7%BB%A7%E7%BB%AD) | Năm sau 'trợ cấp quốc gia' tiếp tục | 1115.2万 |
| 4 | 🔥 Trend/Khác | [后来就2027了](https://www.douyin.com/search/%E5%90%8E%E6%9D%A5%E5%B0%B12027%E4%BA%86) | Rồi sau đó là năm 2027 | 1113万 |
| 5 | ⚽ Thể thao | [追梦结束14年勇士生涯](https://www.douyin.com/search/%E8%BF%BD%E6%A2%A6%E7%BB%93%E6%9D%9F14%E5%B9%B4%E5%8B%87%E5%A3%AB%E7%94%9F%E6%B6%AF) | Giấc mơ kết thúc, 14 năm sự nghiệp Warriors | 1054.6万 |
| 6 | 🔥 Trend/Khác | [展示我的跨年穿搭](https://www.douyin.com/search/%E5%B1%95%E7%A4%BA%E6%88%91%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) | Khoe trang phục giao thừa của tôi | 1054.6万 |
| 7 | 🔥 Trend/Khác | [2027KPL春季赛开战](https://www.douyin.com/search/2027KPL%E6%98%A5%E5%AD%A3%E8%B5%9B%E5%BC%80%E6%88%98) | KPL mùa xuân 2027 khai chiến | 943.2万 |
| 8 | 🔥 Trend/Khác | [古巴驻华大使感谢中方支持](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E9%A9%BB%E5%8D%8E%E5%A4%A7%E4%BD%BF%E6%84%9F%E8%B0%A2%E4%B8%AD%E6%96%B9%E6%94%AF%E6%8C%81) | Đại sứ Cuba tại Trung Quốc cảm ơn sự ủng hộ của Trung Quốc | 941万 |
| 9 | 🔥 Trend/Khác | [原来跨年许愿真的有用](https://www.douyin.com/search/%E5%8E%9F%E6%9D%A5%E8%B7%A8%E5%B9%B4%E8%AE%B8%E6%84%BF%E7%9C%9F%E7%9A%84%E6%9C%89%E7%94%A8) | Hóa ra ước nguyện giao thừa thật sự linh nghiệm | 935.4万 |
| 10 | 🔥 Trend/Khác | [年末将至请健康请幸福请顺利](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E5%B0%86%E8%87%B3%E8%AF%B7%E5%81%A5%E5%BA%B7%E8%AF%B7%E5%B9%B8%E7%A6%8F%E8%AF%B7%E9%A1%BA%E5%88%A9) | Cuối năm sắp tới, chúc sức khỏe, hạnh phúc và suôn sẻ | 933.5万 |
| 11 | 🔥 Trend/Khác | [我的年度满足时刻](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%BB%A1%E8%B6%B3%E6%97%B6%E5%88%BB) | Khoảnh khắc thỏa mãn trong năm của tôi | 925.1万 |
| 12 | 🔥 Trend/Khác | [听永乐大钟108响迎新年](https://www.douyin.com/search/%E5%90%AC%E6%B0%B8%E4%B9%90%E5%A4%A7%E9%92%9F108%E5%93%8D%E8%BF%8E%E6%96%B0%E5%B9%B4) | Nghe chuông Vĩnh Lạc 108 tiếng đón năm mới | 918.6万 |
| 13 | 🔥 Trend/Khác | [湖南耒阳供水注入有害物质系谣言](https://www.douyin.com/search/%E6%B9%96%E5%8D%97%E8%80%92%E9%98%B3%E4%BE%9B%E6%B0%B4%E6%B3%A8%E5%85%A5%E6%9C%89%E5%AE%B3%E7%89%A9%E8%B4%A8%E7%B3%BB%E8%B0%A3%E8%A8%80) | Tin đồn nước sinh hoạt ở Lôi Dương, Hồ Nam bị nhiễm chất độc là tin giả | 918.4万 |
| 14 | 🔥 Trend/Khác | [再见2026你好2027](https://www.douyin.com/search/%E5%86%8D%E8%A7%812026%E4%BD%A0%E5%A5%BD2027) | Tạm biệt 2026, xin chào 2027 | 918.1万 |
| 15 | 🎮 Game/Anime | [愤怒的小鸟游戏上线](https://www.douyin.com/search/%E6%84%A4%E6%80%92%E7%9A%84%E5%B0%8F%E9%B8%9F%E6%B8%B8%E6%88%8F%E4%B8%8A%E7%BA%BF) | Game Angry Birds ra mắt | 917.9万 |
| 16 | 🔥 Trend/Khác | [生成你的专属食物网名](https://www.douyin.com/search/%E7%94%9F%E6%88%90%E4%BD%A0%E7%9A%84%E4%B8%93%E5%B1%9E%E9%A3%9F%E7%89%A9%E7%BD%91%E5%90%8D) | Tạo biệt danh món ăn độc quyền của bạn | 916.5万 |
| 17 | 🔥 Trend/Khác | [人类是由大辣椒进化而来的](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E6%98%AF%E7%94%B1%E5%A4%A7%E8%BE%A3%E6%A4%92%E8%BF%9B%E5%8C%96%E8%80%8C%E6%9D%A5%E7%9A%84) | Loài người tiến hóa từ quả ớt lớn | 887.6万 |
| 18 | 🔥 Trend/Khác | [小蛋糕才是糕手跨年硬通货](https://www.douyin.com/search/%E5%B0%8F%E8%9B%8B%E7%B3%95%E6%89%8D%E6%98%AF%E7%B3%95%E6%89%8B%E8%B7%A8%E5%B9%B4%E7%A1%AC%E9%80%9A%E8%B4%A7) | Bánh kem nhỏ mới là món hot trong dịp giao thừa | 863.8万 |
| 19 | 🔥 Trend/Khác | [我的2026再见啦](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%86%8D%E8%A7%81%E5%95%A6) | Tạm biệt năm 2026 của tôi | 826.3万 |
| 20 | 🔥 Trend/Khác | [吃上懒羊羊同款青草蛋糕](https://www.douyin.com/search/%E5%90%83%E4%B8%8A%E6%87%92%E7%BE%8A%E7%BE%8A%E5%90%8C%E6%AC%BE%E9%9D%92%E8%8D%89%E8%9B%8B%E7%B3%95) | Thưởng thức bánh kem cỏ giống Lười Biếng | 823.5万 |
| 21 | 🔥 Trend/Khác | [晒出我的年度好衣服](https://www.douyin.com/search/%E6%99%92%E5%87%BA%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A5%BD%E8%A1%A3%E6%9C%8D) | Khoe trang phục đẹp nhất năm của tôi | 820.4万 |
| 22 | 🔥 Trend/Khác | [吴克群黄毛回村过年发红包](https://www.douyin.com/search/%E5%90%B4%E5%85%8B%E7%BE%A4%E9%BB%84%E6%AF%9B%E5%9B%9E%E6%9D%91%E8%BF%87%E5%B9%B4%E5%8F%91%E7%BA%A2%E5%8C%85) | Ngô Khắc Quần tóc vàng về quê ăn Tết phát lì xì | 814.2万 |
| 23 | 🔥 Trend/Khác | [2026年度回忆录](https://www.douyin.com/search/2026%E5%B9%B4%E5%BA%A6%E5%9B%9E%E5%BF%86%E5%BD%95) | Hồi ký năm 2026 | 786.1万 |
| 24 | 🔥 Trend/Khác | [跨年的烟火绽放天空](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E7%9A%84%E7%83%9F%E7%81%AB%E7%BB%BD%E6%94%BE%E5%A4%A9%E7%A9%BA) | Pháo hoa giao thừa rực sáng bầu trời | 784.4万 |
| 25 | 🔥 Trend/Khác | [人脉哥吴伯滔byebye2026来了](https://www.douyin.com/search/%E4%BA%BA%E8%84%89%E5%93%A5%E5%90%B4%E4%BC%AF%E6%BB%94byebye2026%E6%9D%A5%E4%BA%86) | Ông trùm quan hệ Ngô Bá Thao, tạm biệt 2026 đã đến | 783.8万 |
| 26 | 🔥 Trend/Khác | [一口气听完2026热门歌曲](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E5%90%AC%E5%AE%8C2026%E7%83%AD%E9%97%A8%E6%AD%8C%E6%9B%B2) | Nghe liền một hơi các ca khúc hot năm 2026 | 779.1万 |
| 27 | 🔥 Trend/Khác | [虞书欣在今天好好吃好开心](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%9C%A8%E4%BB%8A%E5%A4%A9%E5%A5%BD%E5%A5%BD%E5%90%83%E5%A5%BD%E5%BC%80%E5%BF%83) | Ngu Thư Hân hôm nay ăn ngon thật vui | 778.9万 |
| 28 | 🔥 Trend/Khác | [过年气氛组炒货已就位](https://www.douyin.com/search/%E8%BF%87%E5%B9%B4%E6%B0%94%E6%B0%9B%E7%BB%84%E7%82%92%E8%B4%A7%E5%B7%B2%E5%B0%B1%E4%BD%8D) | Nhóm không khí Tết, hạt rang đã sẵn sàng | 777.3万 |
| 29 | 🎮 Game/Anime | [雪中动画老黄六千里绝唱](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E8%80%81%E9%BB%84%E5%85%AD%E5%8D%83%E9%87%8C%E7%BB%9D%E5%94%B1) | Hoàng Lục trong Tuyết Trung Hãn Đao Hành, tuyệt xướng ngàn dặm | 776.1万 |
| 30 | 🔥 Trend/Khác | [美顺与长生好立体的群像](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%A5%BD%E7%AB%8B%E4%BD%93%E7%9A%84%E7%BE%A4%E5%83%8F) | Mỹ Thuận và Trường Sinh, chân dung nhóm đầy sống động | 775.6万 |
| 31 | 🔥 Trend/Khác | [新英雄伏鹤究竟强不强](https://www.douyin.com/search/%E6%96%B0%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E7%A9%B6%E7%AB%9F%E5%BC%BA%E4%B8%8D%E5%BC%BA) | Tân anh hùng Phục Hạc rốt cuộc mạnh không? | 773.8万 |
| 32 | 🔥 Trend/Khác | [展博 我也有勇气跳过很多东西了](https://www.douyin.com/search/%E5%B1%95%E5%8D%9A%20%E6%88%91%E4%B9%9F%E6%9C%89%E5%8B%87%E6%B0%94%E8%B7%B3%E8%BF%87%E5%BE%88%E5%A4%9A%E4%B8%9C%E8%A5%BF%E4%BA%86) | Triển Bác: Tôi cũng có dũng khí bỏ qua nhiều thứ rồi | 773.7万 |
| 33 | 🔥 Trend/Khác | [舒畅的年度穿搭傻妞返场](https://www.douyin.com/search/%E8%88%92%E7%95%85%E7%9A%84%E5%B9%B4%E5%BA%A6%E7%A9%BF%E6%90%AD%E5%82%BB%E5%A6%9E%E8%BF%94%E5%9C%BA) | Thư Sướng thời trang năm nay, Ngốc Nữ trở lại | 773.6万 |
| 34 | 🔥 Trend/Khác | [是唱歌还是演小品我自有分辨](https://www.douyin.com/search/%E6%98%AF%E5%94%B1%E6%AD%8C%E8%BF%98%E6%98%AF%E6%BC%94%E5%B0%8F%E5%93%81%E6%88%91%E8%87%AA%E6%9C%89%E5%88%86%E8%BE%A8) | Là hát hay diễn tiểu phẩm tôi tự phân biệt được | 773.5万 |
| 35 | 🔥 Trend/Khác | [心中之城的2026年终总结](https://www.douyin.com/search/%E5%BF%83%E4%B8%AD%E4%B9%8B%E5%9F%8E%E7%9A%842026%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm 2026 của Thành Phố Trong Tim | 773.1万 |
| 36 | 🔥 Trend/Khác | [贾冰版辣萝卜汤暖心又暖胃](https://www.douyin.com/search/%E8%B4%BE%E5%86%B0%E7%89%88%E8%BE%A3%E8%90%9D%E5%8D%9C%E6%B1%A4%E6%9A%96%E5%BF%83%E5%8F%88%E6%9A%96%E8%83%83) | Canh củ cải cay phiên bản Giả Băng ấm lòng ấm dạ | 773万 |
| 37 | 🔥 Trend/Khác | [年度暧昧报告你知道得太多了](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E6%9A%A7%E6%98%A7%E6%8A%A5%E5%91%8A%E4%BD%A0%E7%9F%A5%E9%81%93%E5%BE%97%E5%A4%AA%E5%A4%9A%E4%BA%86) | Báo cáo mập mờ năm nay, bạn biết quá nhiều rồi | 772.8万 |
| 38 | 🔥 Trend/Khác | [黄子韬徐艺洋终于跳Beggar了](https://www.douyin.com/search/%E9%BB%84%E5%AD%90%E9%9F%AC%E5%BE%90%E8%89%BA%E6%B4%8B%E7%BB%88%E4%BA%8E%E8%B7%B3Beggar%E4%BA%86) | Hoàng Tử Thao và Từ Nghệ Dương cuối cùng cũng nhảy Beggar | 772.8万 |
| 39 | 🎮 Game/Anime | [影视飓风和PEL选手玩游戏](https://www.douyin.com/search/%E5%BD%B1%E8%A7%86%E9%A3%93%E9%A3%8E%E5%92%8CPEL%E9%80%89%E6%89%8B%E7%8E%A9%E6%B8%B8%E6%88%8F) | Ảnh Thị Cương Phong chơi game với tuyển thủ PEL | 772.6万 |
| 40 | 💻 Công nghệ | [交换一张AI新年壁纸](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E4%B8%80%E5%BC%A0AI%E6%96%B0%E5%B9%B4%E5%A3%81%E7%BA%B8) | Trao đổi một hình nền AI năm mới | 772.2万 |
| 41 | 🎮 Game/Anime | [火影阳之力鸣人跑起来吧](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E9%98%B3%E4%B9%8B%E5%8A%9B%E9%B8%A3%E4%BA%BA%E8%B7%91%E8%B5%B7%E6%9D%A5%E5%90%A7) | Naruto Dương Lực chạy lên nào | 772.1万 |
| 42 | 🔥 Trend/Khác | [年度视监报告谁急着解释](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E8%A7%86%E7%9B%91%E6%8A%A5%E5%91%8A%E8%B0%81%E6%80%A5%E7%9D%80%E8%A7%A3%E9%87%8A) | Báo cáo theo dõi năm nay, ai vội vàng giải thích | 772.1万 |
| 43 | 🔥 Trend/Khác | [冷都女神图群发](https://www.douyin.com/search/%E5%86%B7%E9%83%BD%E5%A5%B3%E7%A5%9E%E5%9B%BE%E7%BE%A4%E5%8F%91) | Nữ thần lạnh lùng gửi ảnh nhóm | 772万 |
| 44 | 🎮 Game/Anime | [火影创作者年会太有活了](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%88%9B%E4%BD%9C%E8%80%85%E5%B9%B4%E4%BC%9A%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) | Tiệc thường niên nhà sáng tạo Naruto quá đỉnh | 771.8万 |
| 45 | 🔥 Trend/Khác | [谁能一剁识破这鱼假动作](https://www.douyin.com/search/%E8%B0%81%E8%83%BD%E4%B8%80%E5%89%81%E8%AF%86%E7%A0%B4%E8%BF%99%E9%B1%BC%E5%81%87%E5%8A%A8%E4%BD%9C) | Ai có thể nhận ra động tác giả của con cá này | 771.8万 |
| 46 | 🔥 Trend/Khác | [美式Downtown Girl穿搭](https://www.douyin.com/search/%E7%BE%8E%E5%BC%8FDowntown%20Girl%E7%A9%BF%E6%90%AD) | Trang phục Downtown Girl kiểu Mỹ | 770.8万 |
| 47 | 🎮 Game/Anime | [王者新英雄伏鹤教学](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E6%95%99%E5%AD%A6) | Hướng dẫn chơi tân anh hùng Phục Hạc trong Vương Giả | 770.6万 |
| 48 | 🔥 Trend/Khác | [沧州小炒一上桌米饭遭殃了](https://www.douyin.com/search/%E6%B2%A7%E5%B7%9E%E5%B0%8F%E7%82%92%E4%B8%80%E4%B8%8A%E6%A1%8C%E7%B1%B3%E9%A5%AD%E9%81%AD%E6%AE%83%E4%BA%86) | Món xào Thương Châu lên bàn, cơm gặp họa | 770.6万 |
| 49 | 🎮 Game/Anime | [雪中悍刀行动画故事线解析](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E6%95%85%E4%BA%8B%E7%BA%BF%E8%A7%A3%E6%9E%90) | Phân tích cốt truyện hoạt hình Tuyết Trung Hãn Đao Hành | 770.4万 |
| 50 | 🔥 Trend/Khác | [淡人专属的韩系松弛感穿搭](https://www.douyin.com/search/%E6%B7%A1%E4%BA%BA%E4%B8%93%E5%B1%9E%E7%9A%84%E9%9F%A9%E7%B3%BB%E6%9D%BE%E5%BC%9B%E6%84%9F%E7%A9%BF%E6%90%AD) | Trang phục Hàn Quốc phong cách thư giãn cho người điềm đạm | 770.3万 |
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
