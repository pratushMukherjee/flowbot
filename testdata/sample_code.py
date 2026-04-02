import requests
import json

def fetch_stock_data(ticker):
    url = f"https://api.example.com/stocks/{ticker}"
    response = requests.get(url)
    data = response.json()

    prices = []
    for record in data["prices"]:
        change = record["close"] - record["open"]
        if change > 0.05:
            prices.append(record)

    with open(f"{ticker}_data.json", "w") as f:
        json.dump(prices, f)

    return prices
