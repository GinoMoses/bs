from lightstreamer.client import LightstreamerClient, Subscription
from flask import Flask, jsonify
import threading

app = Flask(__name__)
latest_data = {}

class UrineListener:
    def onItemUpdate(self, update):
        value = update.getValue("Value")
        print(f"Got update: NODE3000005 = {value}")
        latest_data["NODE3000005"] = value

    def onListenStart(self, subscription):
        print("Listener started")

    def onSubscription(self):
        print("Subscribed successfully")

    def onSubscriptionError(self, code, message):
        print(f"Subscription error {code}: {message}")

    def onRealMaxFrequency(self, frequency):
        pass

def start_lightstreamer():
    client = LightstreamerClient("https://push.lightstreamer.com", "ISSLIVE")

    sub = Subscription("MERGE", ["NODE3000005"], ["Value"])
    sub.addListener(UrineListener())

    client.subscribe(sub)
    client.connect()

threading.Thread(target=start_lightstreamer, daemon=True).start()

@app.route("/data")
def get_data():
    return jsonify(latest_data)

if __name__ == "__main__":
    app.run(port=5000)
