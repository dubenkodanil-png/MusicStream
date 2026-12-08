import io,wave,math,struct,os
from playwright.sync_api import sync_playwright
b=io.BytesIO()
with wave.open(b,'wb') as w:
 w.setnchannels(1);w.setsampwidth(2);w.setframerate(8000);w.writeframes(b''.join(struct.pack('<h',int(1600*math.sin(2*math.pi*440*i/8000))) for i in range(32000)))
base=os.environ.get('YMS_TEST_URL','http://127.0.0.1:17952')
with sync_playwright() as p:
 browser=p.chromium.launch(executable_path=os.environ.get('YMS_CHROMIUM','/usr/bin/chromium'),headless=True,args=['--no-sandbox','--autoplay-policy=no-user-gesture-required'])
 page=browser.new_page();errors=[];page.on('pageerror',lambda e: errors.append(str(e)))
 page.route('https://music.yandex.ru/test-*.wav',lambda route: route.fulfill(status=200,content_type='audio/wav',body=b.getvalue()))
 page.goto(base);page.wait_for_function("document.getElementById('version').textContent==='v2.0.0'")
 page.locator('#musicToken').fill('mock-authorized-token');page.locator('#saveMusic').click();page.wait_for_function("document.getElementById('musicAuth').textContent.startsWith('Токен сохранён')")
 for name in ['First','Second']:
  page.locator('#query').fill(name);page.locator('#add button').click();page.wait_for_function("document.getElementById('query').value==='' ")
 page.locator('#startPlayer').click()
 page.wait_for_function("document.getElementById('track').textContent==='First' && !document.getElementById('audio').paused")
 widget=browser.new_page();widget.goto(base+'/overlay');widget.wait_for_function("document.getElementById('title').textContent==='First' && document.getElementById('widget').style.display==='flex'")
 page.wait_for_function("document.getElementById('track').textContent==='Second' && !document.getElementById('audio').paused",timeout=15000)
 widget.wait_for_function("document.getElementById('title').textContent==='Second'",timeout=10000)
 page.wait_for_function("document.getElementById('count').textContent==='0'",timeout=15000)
 widget.wait_for_function("document.getElementById('widget').style.display==='none'",timeout=10000)
 assert not errors,errors
 print('PASS: 2 actual synthetic audio clips played sequentially; queue drained and OBS updated then hid; no JS errors')
 browser.close()
