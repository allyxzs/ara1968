#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACC = (34, 211, 238)
BG, PANEL, LINE, TXT, MUT = (11,15,23), (22,32,47), (38,52,76), (232,237,245), (159,176,199)
TITLE = 'Middle Eastern Mezze Planner'
SUB = 'Mezze spreads, breads and salads, planned for the whole table.'
STATS = [('Guests', 6), ('Hummus (g)', 360), ('Pita breads', 9), ('Total (g)', 2040)]
N = 1968

def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        p = base + name
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def motif(d, cx, cy, s, phase=0.0):
    # Mezze table: one big round table, bowls in a circle, pita in the middle.
    cols = [(167,139,250), (74,222,128), (248,113,113),
            (248,250,252), (51,65,85), (251,146,60)]
    R = 96*s
    d.ellipse([cx-R, cy-R, cx+R, cy+R], fill=(16,24,38), outline=ACC, width=4)
    d.ellipse([cx-R+14*s, cy-R+14*s, cx+R-14*s, cy+R-14*s], outline=LINE, width=2)
    def bowl(x, y, r, col):
        d.ellipse([x-r, y-r, x+r, y+r], fill=PANEL, outline=col, width=3)
        d.ellipse([x-r+7*s, y-r+7*s, x+r-7*s, y+r-7*s], fill=col)
        d.ellipse([x-6*s, y-7*s, x+1*s, y-1*s], fill=(248,250,252))
    bowl(cx, cy, 34*s, (245,217,168))
    for i, col in enumerate(cols):
        ang = math.radians(-90 + i*60 + 4*math.sin(phase))
        x, y = cx + 66*s*math.cos(ang), cy + 66*s*math.sin(ang)
        bowl(x, y, 23*s, col)
    d.polygon([(cx, cy-16*s), (cx+16*s, cy), (cx, cy+16*s), (cx-16*s, cy)], fill=ACC)

def frame(wpx, hpx, phase=0.0, full=True):
    img = Image.new("RGB", (wpx, hpx), BG)
    d = ImageDraw.Draw(img)
    for i in range(160):
        d.line([(wpx-i*3, 0), (wpx, i*2)], fill=tuple(int(BG[c]+(ACC[c]-BG[c])*0.10*(1-i/160)) for c in range(3)))
    d.text((48, 40), f"ara{N}", font=font(30, True), fill=ACC)
    d.text((48, 82), TITLE, font=font(44 if full else 34, True), fill=TXT)
    d.text((48, 140 if full else 128), SUB[:74], font=font(21), fill=MUT)
    for i, lab in enumerate(("EN", "PT", "ES")):
        x = wpx-250+i*66
        d.rounded_rectangle([x, 44, x+56, 84], radius=20, fill=ACC if i == 0 else PANEL, outline=LINE)
        d.text((x+14, 54), lab, font=font(19, True), fill=BG if i == 0 else MUT)
    motif(d, wpx//2, int(hpx*0.52), 1.45 if full else 1.05, phase)
    if full:
        cw = (wpx-96-3*16)//4
        for i, (lab, val) in enumerate(STATS[:4]):
            x = 48+i*(cw+16); y = hpx-168
            d.rounded_rectangle([x, y, x+cw, y+118], radius=18, fill=PANEL, outline=LINE, width=2)
            d.text((x+20, y+18), str(val), font=font(38, True), fill=ACC)
            d.text((x+20, y+72), lab.upper()[:26], font=font(16, True), fill=MUT)
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1280, 800).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(800, 500, phase=i*0.45, full=False) for i in range(14)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("assets ok")

if __name__ == "__main__":
    main()
