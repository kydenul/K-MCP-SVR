
# QWeather

天气查询 MCP Server

高德key：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
私钥：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

```shell
https://restapi.amap.com/v3/weather/weatherInfo?city=110101&key=<key>&address=<国家、省份、城市、区县、城镇、乡村、街道、门牌号码、屋邨、大厦>
https://restapi.amap.com/v3/geocode/geo?address=北京市朝阳区阜通东大街6号&output=XML&key=<用户的key>
```

```JSON
{"status":"1","count":"1","info":"OK","infocode":"10000","lives":[{"province":"北京","city":"东城区","adcode":"110101","weather":"阴","temperature":"25","winddirection":"南","windpower":"≤3","humidity":"27","reporttime":"2025-09-18 16:33:39","temperature_float":"25.0","humidity_float":"27.0"}]}
```

[天气获取相关文档](https://lbs.amap.com/api/webservice/guide/api/weatherinfo/)
[位置编码](https://restapi.amap.com/v3/geocode/geo?parameters)
