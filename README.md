Cuatro programas independientes (no forman una misma aplicación), cada uno en su propio contenedor:

1) bmi-cli (Python): programa de línea de comandos que calcula el IMC a partir de variables de entorno.
   - Lenguaje: Python
   - Tipo: CLI (el contenedor corre y termina)
   - Uso:
       docker build -t USER/bmi-cli:v1 ./bmi-cli
       docker run --rm -e WEIGHT_KG=70 -e HEIGHT_M=1.75 USER/bmi-cli:v1
   - Subida:
       docker push USER/bmi-cli:v1

2) echo-server (Node.js): servidor HTTP muy simple que hace echo del texto recibido.
   - Lenguaje: JavaScript (Node.js)
   - Tipo: Web API
   - Uso:
       docker build -t USER/echo-server:v1 ./echo-server
       docker run -p 3001:3001 USER/echo-server:v1
       curl "http://localhost:3001/echo?text=hola"
   - Subida:
       docker push USER/echo-server:v1

3) rand-api (Go): servicio HTTP que devuelve números aleatorios.
   - Lenguaje: Go
   - Tipo: Web API
   - Uso:
       docker build -t USER/rand-api:v1 ./rand-api
       docker run -p 8081:8081 USER/rand-api:v1
       curl http://localhost:8081/rand
   - Subida:
       docker push USER/rand-api:v1

4) hello-php (PHP + Apache): página web mínima.
   - Lenguaje: PHP
   - Tipo: Web
   - Uso:
       docker build -t USER/hello-php:v1 ./hello-php
       docker run -p 8001:80 USER/hello-php:v1
       Abrir http://localhost:8001
   - Subida:
       docker push USER/hello-php:v1

Nota: reemplaza USER por tu usuario de Docker Hub y ejecuta 'docker login' una vez antes.