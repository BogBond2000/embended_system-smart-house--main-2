#include <WiFi.h>
#include <Wire.h>
#include <Adafruit_BME280.h>
#include <Adafruit_Sensor.h>
#include <Adafruit_INA260.h>
#include <Adafruit_PWMServoDriver.h>

const char* ssid = "your_wifi";
const char* password = "your_password";
const char* serverIP = "192.168.1.100";
const int serverPort = 8080;

#define LED_PIN 2
#define PCA9685_ADDR 0x40

Adafruit_BME280 bme;
Adafruit_INA260 ina260;
Adafruit_PWMServoDriver pca = Adafruit_PWMServoDriver(PCA9685_ADDR);

#define FAN_CHANNEL 0

unsigned long lastRead = 0;
const unsigned long readInterval = 300000;

void setup() {
  Serial.begin(115200);
  Wire.begin();
  pinMode(LED_PIN, OUTPUT);
  
  if (!bme.begin(0x76)) {
    Serial.println("BME280 не найден!");
  } else {
    Serial.println("BME280 OK");
  }
  
  if (!ina260.begin()) {
    Serial.println("INA260 не найден!");
  } else {
    Serial.println("INA260 OK");
  }
  
  pca.begin();
  pca.setOscillatorFrequency(27000000);
  pca.setPWMFreq(1600);
  Serial.println("PCA9685 OK");
  
  WiFi.begin(ssid, password);
  while (WiFi.status() != WL_CONNECTED) {
    delay(500);
    Serial.print(".");
  }
  Serial.println("WiFi подключен!");
  Serial.println(WiFi.localIP());
}

void loop() {
  if (millis() - lastRead > readInterval) {
    lastRead = millis();
    
    float temp = bme.readTemperature();
    float humidity = bme.readHumidity();
    float pressure = bme.readPressure() / 100.0;
    
    float current = ina260.readCurrent();
    float voltage = ina260.readBusVoltage();
    float power = ina260.readPower();
    
    Serial.println("Чтение датчиков: T=" + String(temp) + " H=" + String(humidity));
    
    sendData(temp, humidity, pressure, current, voltage, power);
    getCommands();
  }
  
  delay(1000);
}

void sendData(float temp, float humidity, float pressure, float current, float voltage, float power) {
  WiFiClient client;
  
  if (client.connect(serverIP, serverPort)) {
    String data = "temp=" + String(temp) + 
                  "&humidity=" + String(humidity) + 
                  "&pressure=" + String(pressure) +
                  "&current=" + String(current) +
                  "&voltage=" + String(voltage) +
                  "&power=" + String(power);
    
    client.print("POST /api/sensors HTTP/1.1\r\n");
    client.print("Host: " + String(serverIP) + "\r\n");
    client.print("Content-Type: application/x-www-form-urlencoded\r\n");
    client.print("Content-Length: " + String(data.length()) + "\r\n\r\n");
    client.print(data);
    
    Serial.println("Данные отправлены на сервер");
    
    delay(100);
    client.stop();
  } else {
    Serial.println("Ошибка подключения к серверу");
  }
}

void getCommands() {
  WiFiClient client;
  
  if (client.connect(serverIP, serverPort)) {
    client.print("GET /api/commands HTTP/1.1\r\n");
    client.print("Host: " + String(serverIP) + "\r\n\r\n");
    
    delay(200);
    
    String response = "";
    while (client.available()) {
      response += char(client.read());
    }
    
    int ledStart = response.indexOf("\"led\":");
    int fanStart = response.indexOf("\"fan\":");
    
    if (ledStart > 0) {
      int ledValue = response.substring(ledStart + 6, ledStart + 10).toInt();
      if (ledValue == 1) {
        digitalWrite(LED_PIN, HIGH);
        Serial.println("Лампочка ВКЛ");
      } else {
        digitalWrite(LED_PIN, LOW);
        Serial.println("Лампочка ВЫКЛ");
      }
    }
    
    if (fanStart > 0) {
      int fanEnd = response.indexOf(",", fanStart);
      if (fanEnd < 0) fanEnd = response.indexOf("}", fanStart);
      int fanValue = response.substring(fanStart + 6, fanEnd).toInt();
      
      pca.setPWM(FAN_CHANNEL, 0, fanValue);
      Serial.println("Вентилятор: " + String(fanValue));
    }
    
    client.stop();
  }
}
