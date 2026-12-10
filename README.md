Управление postgres
`pg_ctl start/stop`

Запуск generate-api\
`bash make generate-api`\
или\
`bash ./scripts/generate.sh`


`$env:Path = 'C:\Program Files\Git\bin;' + $env:Path`\
`$env:Path = 'C:\Users\kb123\Downloads\protoc\bin;' + $env:Path`


Swagger запускается на 
http://localhost:8080/docs/index.html

Kafka UI на 
http://localhost:8082/

## Как работает проект
8080 rest api listener\
50051 grpc points-service listener\
5432 postgres listener

### Уровень БД
### Сущность ТОЧКА
ID   uint64\
Name string\
Type string\
Long float64\
Lati float64

### Сущность ДОРОГА
ID   uint64\
Length float64\
p_id_start uint64\
p_id_end uint64

### Сущность МАРШРУТ
ID   uint64\
Length float64\
r_points [uint64]

### Уровень сервиса
### Сущность ТОЧКА
ID   uint64\
Name string\
Type string\
Long float64\
Lati float64

### Сущность ДОРОГА
ID   uint64\
Length float64\
PointStart uint64\
PointEnd uint64

### Сущность ТОЧКА И СВЯЗАННЫЕ ДОРОГИ
ID             uint64
Name           string
Type           string
Long           float64
Lati           float64
ConnectedRoads []Road

Задачи
1. Подключить сервис маршрутов к redis
2. Сделать логику сервиса для маршрутов
3. Подключить сервис маршрутов к kafka