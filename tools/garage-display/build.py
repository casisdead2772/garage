"""Garage Display: glyphs are centre lines, expanded to outlines and compiled to TTF/WOFF2."""
from pathlib import Path
from shapely.geometry import LineString, Polygon, box
from shapely.ops import unary_union
from shapely.affinity import scale, translate
from shapely.geometry.polygon import orient
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.feaLib.builder import addOpenTypeFeaturesFromString
CAP, XH, ASC, DESC = 700, 530, 740, -170

class Pen:
    def __init__(s, W, H, V, h, R):
        s.W, s.H, s.V, s.h, s.R = W, H, V, h, R
        s.l, s.r, s.b, s.t, s.m, s.c = V/2, W-V/2, h/2, H-h/2, H/2, W/2
        s.parts = []
    def fillet(s, pts, closed):
        P = [(p[0], p[1], p[2] if len(p) > 2 else s.R) for p in pts]
        n, out = len(P), []
        for i, (x, y, r) in enumerate(P):
            if not closed and i in (0, n-1): out.append((x, y)); continue
            a, b = P[i-1], P[(i+1) % n]
            def lim(q, j):
                d = ((q[0]-x)**2+(q[1]-y)**2)**.5
                free = not closed and j in (0, n-1)
                return d, min(r, d if free else d/2)
            da, ra = lim(a, i-1); db, rb = lim(b, (i+1) % n)
            k = min(ra, rb)
            if k < 1: out.append((x, y)); continue
            p0 = (x+(a[0]-x)*k/da, y+(a[1]-y)*k/da); p3 = (x+(b[0]-x)*k/db, y+(b[1]-y)*k/db)
            q = .66  # above .55 a corner is squarer than a circle
            p1 = tuple(p0[j]+((x, y)[j]-p0[j])*q for j in (0, 1)); p2 = tuple(p3[j]+((x, y)[j]-p3[j])*q for j in (0, 1))
            for z in range(17):
                u = z/16; v = 1-u
                out.append(tuple(v**3*p0[j]+3*v*v*u*p1[j]+3*v*u*u*p2[j]+u**3*p3[j] for j in (0, 1)))
        return out
    def line(s, *pts, closed=False, clip=None, V=None, h=None):
        V, h = V or s.V, h or s.h
        q = s.fillet(pts, closed)
        if closed: q = q+[q[0], q[1]]
        g = scale(LineString(q), 1, V/h, origin=(0, 0)).buffer(V/2, cap_style=2, join_style=2, mitre_limit=4)
        g = scale(g, 1, h/V, origin=(0, 0))
        if clip: g = g.intersection(box(-300, clip[0], 2000, clip[1]))
        s.parts.append(g); return s
    def diag(s, x0, y0, x1, y1, V=None):
        dx, dy = x1-x0, y1-y0; e = .3
        return s.line((x0-dx*e, y0-dy*e), (x1+dx*e, y1+dy*e), clip=(min(y0, y1), max(y0, y1)), V=V)
    def stem(s, x, y0=0, y1=None): return s.line((x, y0), (x, s.H if y1 is None else y1))
    def bar(s, y, x0, x1): return s.line((x0, y), (x1, y))
    def dot(s, x, y, k=1.0):
        a, r = s.V*k/2, s.V*k*.22
        s.parts.append(box(x-a+r, y-a+r, x+a-r, y+a-r).buffer(r)); return s
    def ring(s, y0=None, y1=None, l=None, r=None):
        l, r = l or s.l, r or s.r; y0 = s.b if y0 is None else y0; y1 = s.t if y1 is None else y1
        return s.line((l, y0), (r, y0), (r, y1), (l, y1), closed=True)
    def geom(s): return unary_union(s.parts).buffer(0)

# --- shapes shared by capitals and by Cyrillic lowercase, which is small capitals ---
def A(p): p.line((p.l-p.W*.09,-p.H*.25),(p.W*.27,p.t,p.R*.7),(p.W*.73,p.t,p.R*.7),(p.r+p.W*.09,-p.H*.25),clip=(0,p.H)).bar(p.H*.29,p.W*.18,p.W*.82)
def B(p): p.stem(p.l).line((p.l,p.t),(p.r-p.W*.05,p.t),(p.r-p.W*.05,p.H*.52),(p.l,p.H*.52)).line((p.l,p.H*.52),(p.r,p.H*.52),(p.r,p.b),(p.l,p.b))
def Be(p): p.stem(p.l).bar(p.t,p.l,p.W*.92).line((p.l,p.H*.56),(p.r,p.H*.56),(p.r,p.b),(p.l,p.b))
def Ge(p): p.stem(p.l).bar(p.t,p.l,p.W)
def De(p):
    L,R=p.W*.17,p.W*.85
    p.line((L-p.W*.04,p.b),(L+p.W*.09,p.t,p.R*.6),(R,p.t,0),(R,p.b)).bar(p.b,0,p.W).stem(p.l*.92,-p.H*.17,p.h).stem(p.W-p.l*.92,-p.H*.17,p.h)
def E(p): p.stem(p.l).bar(p.t,p.l,p.W).bar(p.m,p.l,p.W*.9).bar(p.b,p.l,p.W)
def F(p): p.stem(p.l).bar(p.t,p.l,p.W).bar(p.H*.46,p.l,p.W*.9)
def Zhe(p):
    p.stem(p.c)
    for a,b in((p.l,p.c-p.V*.2),(p.W-p.l,p.c+p.V*.2)): p.diag(a,p.H,b,p.m).diag(b,p.m,a,0)
def Ze(p):
    m=p.H*.52
    p.line((p.l,p.H*.72),(p.l,p.t),(p.r-p.W*.03,p.t),(p.r-p.W*.03,m),(p.W*.34,m)).line((p.W*.34,m),(p.r,m),(p.r,p.b),(p.l,p.b),(p.l,p.H*.28))
def I_(p): p.stem(p.l).stem(p.r).diag(p.l,p.H*.10,p.r,p.H*.90)
def Ka(p): p.stem(p.l).diag(p.W*.30,p.m,p.r,p.H).diag(p.W*.30,p.m,p.r+p.V*.06,0)
def El(p): p.line((0,p.b),(p.W*.17,p.b,p.R*.7),(p.W*.25,p.t,p.R*.6),(p.r,p.t,0),(p.r,0))
def Em(p): p.stem(p.l).stem(p.r).diag(p.l,p.H,p.c,p.H*.22).diag(p.c,p.H*.22,p.r,p.H)
def En(p): p.stem(p.l).stem(p.r).bar(p.m,p.l,p.r)
def O(p): p.ring()
def Pe(p): p.line((p.l,0),(p.l,p.t,0),(p.r,p.t,0),(p.r,0))
def P(p): p.stem(p.l).line((p.l,p.t),(p.r,p.t),(p.r,p.H*.40),(p.l,p.H*.40))
def C(p): p.line((p.r,p.H*.68),(p.r,p.t),(p.l,p.t),(p.l,p.b),(p.r,p.b),(p.r,p.H*.32))
def T(p): p.stem(p.c).bar(p.t,0,p.W)
def U_cy(p): p.line((p.l,p.H),(p.l,p.H*.40),(p.r,p.H*.40,0)).line((p.r,p.H),(p.r,p.b),(p.W*.08,p.b))
def Ef(p): p.ring(p.H*.14,p.H*.86).stem(p.c)
def X(p): p.diag(p.l,p.H,p.r,0).diag(p.l,0,p.r,p.H)
def Tse(p):
    R=p.r-p.V*.55
    p.line((p.l,p.H),(p.l,p.b,0),(p.W,p.b)).stem(R).stem(p.r,-p.H*.17,p.h)
def Che(p): p.line((p.l,p.H),(p.l,p.H*.40),(p.r,p.H*.40)).stem(p.r)
def Sha(p): p.line((p.l,p.H),(p.l,p.b,0),(p.r,p.b,0),(p.r,p.H)).stem(p.c)
def Shcha(p):
    R=p.r-p.V*.55
    p.line((p.l,p.H),(p.l,p.b,0),(p.W,p.b)).stem(R).stem((p.l+R)/2).stem(p.r,-p.H*.17,p.h)
def Soft(p): p.stem(p.l).line((p.l,p.H*.58),(p.r,p.H*.58),(p.r,p.b),(p.l,p.b))
def Hard(p):
    x=p.W*.17+p.V/2
    p.bar(p.t,0,x).stem(x).line((x,p.H*.58),(p.r,p.H*.58),(p.r,p.b),(x,p.b))
def Yery(p):
    x=p.W*.66; p.stem(p.l).line((p.l,p.H*.58),(x,p.H*.58),(x,p.b),(p.l,p.b)).stem(p.r)
def Erev(p): p.line((p.l,p.H*.70),(p.l,p.t),(p.r,p.t),(p.r,p.b),(p.l,p.b),(p.l,p.H*.30)).bar(p.m,p.W*.34,p.r)
def Yest(p): p.line((p.r,p.H*.70),(p.r,p.t),(p.l,p.t),(p.l,p.b),(p.r,p.b),(p.r,p.H*.30)).bar(p.m,p.l,p.W*.66)
def Yu(p): p.stem(p.l).bar(p.m,p.l,p.W*.36).ring(l=p.W*.32+p.V/2)
def Ya(p): p.stem(p.r).line((p.r,p.t),(p.l,p.t),(p.l,p.H*.42),(p.r,p.H*.42)).diag(p.W*.52,p.H*.42,p.l,0)
def I(p): p.stem(p.l)
# --- Latin capitals ---
def D(p): p.line((p.l,p.b,0),(p.r,p.b),(p.r,p.t),(p.l,p.t,0),closed=True)
def G(p): p.line((p.r,p.H*.70),(p.r,p.t),(p.l,p.t),(p.l,p.b),(p.r,p.b),(p.r,p.H*.47,0),(p.W*.52,p.H*.47))
def J(p): p.line((p.r,p.H),(p.r,p.b),(p.l,p.b),(p.l,p.H*.32))
def L(p): p.stem(p.l).bar(p.b,p.l,p.W)
def N(p): p.stem(p.l).stem(p.r).diag(p.l,p.H*.95,p.r,p.H*.05)
def Q(p): p.ring().diag(p.W*.60,p.H*.34,p.r+p.V*.12,-p.H*.05)
def R_(p): P(p); p.diag(p.W*.50,p.H*.40,p.r,0)
def S(p): p.line((p.r,p.H*.70),(p.r,p.t),(p.l,p.t),(p.l,p.H*.51),(p.r,p.H*.51),(p.r,p.b),(p.l,p.b),(p.l,p.H*.30))
def U(p): p.line((p.l,p.H),(p.l,p.b),(p.r,p.b),(p.r,p.H))
def Vv(p): p.line((p.l-p.W*.07,p.H*1.25),(p.W*.40,p.b,40),(p.W*.60,p.b,40),(p.r+p.W*.07,p.H*1.25),clip=(0,p.H))
def Ww(p):
    a=p.V*.92; w=p.W
    for x0,x1,x2 in((p.l,w*.27,p.c),(p.c,w*.73,p.r)): p.diag(x0,p.H,x1,0,V=a).diag(x1,0,x2,p.H,V=a)
def Y(p): p.stem(p.c,0,p.H*.45).diag(p.l,p.H,p.c,p.H*.36).diag(p.r,p.H,p.c,p.H*.36)
def Z(p): p.bar(p.t,0,p.W).bar(p.b,0,p.W).diag(p.l*1.2,p.h*.5,p.W-p.l*1.2,p.H-p.h*.5)
# --- Latin lowercase ---
def a(p): p.line((p.W*.10,p.t),(p.r,p.t),(p.r,0)).line((p.r,p.H*.57),(p.l,p.H*.57),(p.l,p.b),(p.r,p.b))
def b(p): p.stem(p.l,0,ASC); O(p)
def d(p): p.stem(p.r,0,ASC); O(p)
def e(p): p.line((p.l,p.H*.49),(p.r,p.H*.49,0),(p.r,p.t),(p.l,p.t),(p.l,p.b),(p.W*.94,p.b))
def f(p): p.line((p.W*.42,0),(p.W*.42,ASC-p.h/2),(p.W,ASC-p.h/2)).bar(p.t,0,p.W*.95)
def g(p): p.ring().line((p.r,p.H),(p.r,DESC+p.h/2),(p.W*.10,DESC+p.h/2))
def h(p): p.stem(p.l,0,ASC).line((p.l,p.t),(p.r,p.t),(p.r,0))
def i(p): p.stem(p.l).dot(p.l,ASC-p.V*.46)
def j(p): p.line((p.r,p.H),(p.r,DESC+p.h/2),(0,DESC+p.h/2)).dot(p.r,ASC-p.V*.46)
def k(p): Ka(p); p.stem(p.l,0,ASC)
def l(p): p.line((p.l,ASC),(p.l,p.b),(p.W,p.b))
def m(p): p.stem(p.l).line((p.l,p.t),(p.c,p.t),(p.c,0)).line((p.c-20,p.t),(p.r,p.t),(p.r,0))
def n(p): p.stem(p.l).line((p.l,p.t),(p.r,p.t),(p.r,0))
def p_(p): p.stem(p.l,DESC); O(p)
def q(p): p.stem(p.r,DESC); O(p)
def r(p): p.stem(p.l).line((p.l,p.b),(p.l,p.t),(p.W,p.t))
def t(p): p.line((p.W*.40,ASC-50),(p.W*.40,p.b),(p.W,p.b)).bar(p.t,0,p.W*.97)
def u(p): p.stem(p.r).line((p.l,p.H),(p.l,p.b),(p.r,p.b))
def y(p): p.line((p.l,p.H),(p.l,p.b),(p.r,p.b)).line((p.r,p.H),(p.r,DESC+p.h/2),(p.W*.10,DESC+p.h/2))
def be(p): p.ring().line((p.l,p.m),(p.l,ASC-p.h/2),(p.W*.95,ASC-p.h/2))
def ef(p): p.ring().stem(p.c,DESC,ASC)
# --- figures ---
def n1(p): x=p.W*.60; p.stem(x).line((p.W*.14,p.H*.74),(x,p.H-p.h*.55),clip=(0,p.H))
def n2(p): m=p.H*.51; p.line((p.l,p.H*.70),(p.l,p.t),(p.r,p.t),(p.r,m),(p.l,m),(p.l,p.b,0),(p.W,p.b))
def n4(p): p.line((p.l,p.H),(p.l,p.H*.27,0),(p.W,p.H*.27)).stem(p.W*.72,0,p.H*.62)
def n5(p): m=p.H*.57; p.line((p.W*.95,p.t),(p.l,p.t,0),(p.l,m,0),(p.r,m),(p.r,p.b),(p.l,p.b),(p.l,p.H*.27))
def n6(p): m=p.H*.57; p.line((p.r,p.H*.74),(p.r,p.t),(p.l,p.t),(p.l,p.b),(p.r,p.b),(p.r,m),(p.l,m))
def n7(p): p.line((0,p.t),(p.r,p.t,60),(p.W*.30,-p.H*.2),clip=(0,p.H))
def n8(p): m=p.H*.52; p.ring(m,p.t,p.l+14,p.r-14).ring(p.b,m)
def n9(p): m=p.H*.43; p.line((p.l,p.H*.26),(p.l,p.b),(p.r,p.b),(p.r,p.t),(p.l,p.t),(p.l,m),(p.r,m))

caps=dict(А=(A,660),Б=(Be,590),В=(B,600),Г=(Ge,500),Д=(De,740),Е=(E,540),Ж=(Zhe,900),З=(Ze,570),И=(I_,630),К=(Ka,610),Л=(El,680),М=(Em,760),Н=(En,620),О=(O,640),П=(Pe,620),Р=(P,590),С=(C,600),Т=(T,580),У=(U_cy,600),Ф=(Ef,800),Х=(X,640),Ц=(Tse,690),Ч=(Che,590),Ш=(Sha,850),Щ=(Shcha,920),Ъ=(Hard,700),Ы=(Yery,800),Ь=(Soft,580),Э=(Erev,600),Ю=(Yu,880),Я=(Ya,600),І=(I,126),Є=(Yest,600),
 A=(A,660),B=(B,600),C=(C,600),D=(D,630),E=(E,540),F=(F,530),G=(G,630),H=(En,620),I=(I,126),J=(J,530),K=(Ka,610),L=(L,510),M=(Em,760),N=(N,630),O=(O,640),P=(P,590),Q=(Q,640),R=(R_,600),S=(S,590),T=(T,580),U=(U,620),V=(Vv,650),W=(Ww,960),X=(X,640),Y=(Y,640),Z=(Z,570))
lows=dict(a=(a,510),b=(b,530),c=(C,490),d=(d,530),e=(e,520),f=(f,370),g=(g,530),h=(h,520),i=(i,114),j=(j,230),k=(k,510),l=(l,210),m=(m,800),n=(n,520),o=(O,530),p=(p_,530),q=(q,530),r=(r,360),s=(S,480),t=(t,370),u=(u,520),v=(Vv,540),w=(Ww,790),x=(X,530),y=(y,520),z=(Z,470),
 а=(a,510),б=(be,530),в=(B,500),г=(Ge,400),д=(De,610),е=(e,520),ж=(Zhe,740),з=(Ze,470),и=(I_,530),к=(Ka,510),л=(El,560),м=(Em,640),н=(En,520),о=(O,530),п=(Pe,520),р=(p_,530),с=(C,490),т=(T,470),у=(y,520),ф=(ef,700),х=(X,530),ц=(Tse,580),ч=(Che,490),ш=(Sha,730),щ=(Shcha,790),ъ=(Hard,580),ы=(Yery,680),ь=(Soft,480),э=(Erev,490),ю=(Yu,740),я=(Ya,500),і=(i,114),є=(Yest,490))
figs={'0':O,'1':n1,'2':n2,'3':Ze,'4':n4,'5':n5,'6':n6,'7':n7,'8':n8,'9':n9}
glyphs={}   # char -> (geometry, advance)
RND=set('ОСЭЄOCGQDоcеeсoдэєбb')
OPEN=set('ТУХЧTVWXYZAАЛДтуxхvwzzfrtлдчjJЪъ7')
def put(ch,g,W,sb): glyphs[ch]=(translate(g,sb,0),round(W+2*sb))
def bearing(ch,base): return base*(.42 if ch in OPEN else .82 if ch in RND else 1)
for ch,(fn,W) in caps.items(): p=Pen(W,CAP,126,106,185); fn(p); put(ch,p.geom(),W,bearing(ch,58))
for ch,(fn,W) in lows.items(): p=Pen(W,XH,114,94,155); fn(p); put(ch,p.geom(),W,bearing(ch,50))
for ch,fn in figs.items(): p=Pen(550,CAP,126,106,175); fn(p); put(ch,p.geom(),550,42)
# --- accents ---
def accented(new,base,mark,low):
    g,adv=glyphs[base]; top=XH if low else CAP; c=adv/2; V=100 if low else 108
    p=Pen(100,top,V,86,60); y0=top+62
    if mark=='acute': p.line((c-40,y0-40),(c+75,y0+190),clip=(y0,y0+135))
    if mark=='dot': p.dot(c,y0+60)
    if mark=='uml': p.dot(c-105,y0+60).dot(c+105,y0+60)
    if mark=='breve': p.line((c-125,y0+135),(c-125,y0+43),(c+125,y0+43),(c+125,y0+135),V=80,h=76)
    if mark=='ogonek': x=adv-(118 if low else 120); p.line((x,30),(x-55,-128,50),(x+70,-128),V=74,h=70)
    if mark=='slash': p.line((-15,(ASC if low else CAP)*.38),(270 if low else 330,(ASC if low else CAP)*.38+(150 if low else 175)),V=92,h=84)
    glyphs[new]=(unary_union([g]+p.parts),adv)
for s,mk in(('óo ćc ńn śs źz ÓO ĆC ŃN ŚS ŹZ','acute'),('żz ŻZ','dot'),('ąa ęe ĄA ĘE','ogonek'),('łl ŁL','slash'),('ёе ЁЕ','uml'),('йи ЙИ ўу ЎУ','breve')):
    for n_,b_ in s.split(): accented(n_,b_,mk,b_.islower())
# --- punctuation ---
def pun(ch,W,fn,sb=48,V=126,h=106,H=CAP): p=Pen(W,H,V,h,120); fn(p); put(ch,p.geom(),W,sb)
def comma(p,y=63): p.dot(63,y).line((90,y),(30,y-150),V=66,h=66)
def chev(p,flip):
    for o in(0,190):
        a_,b_=(o+190,o+40) if not flip else (o+30,o+180)
        p.diag(a_,470,b_,280,V=100).diag(b_,280,a_,90,V=100)
pun('.',126,lambda p:p.dot(63,63)); pun(',',126,comma); pun(':',126,lambda p:p.dot(63,63).dot(63,440)); pun(';',126,lambda p:(comma(p),p.dot(63,440)))
pun('·',126,lambda p:p.dot(63,350)); pun('!',126,lambda p:p.stem(63,215,700).dot(63,63))
pun('?',510,lambda p:p.line((p.l,500),(p.l,p.t),(p.r,p.t),(p.r,370),(p.c,370),(p.c,205)).dot(p.c,63))
pun('-',280,lambda p:p.bar(300,0,280)); pun('–',460,lambda p:p.bar(300,0,460)); pun('—',760,lambda p:p.bar(300,0,760)); pun('−',460,lambda p:p.bar(350,20,440))
pun('+',480,lambda p:p.bar(350,0,480).stem(240,120,580)); pun('/',400,lambda p:p.diag(50,-60,350,760),20)
pun('«',410,lambda p:chev(p,False)); pun('»',410,lambda p:chev(p,True))
pun('(',240,lambda p:p.line((240,780),(63,780),(63,-80),(240,-80))); pun(')',240,lambda p:p.line((0,780),(177,780),(177,-80),(0,-80)))
pun('"',300,lambda p:p.stem(63,470,700).stem(237,470,700))
def pct(p): p.diag(210,0,590,700,V=100); p.ring(405,660,50,270); p.ring(40,295,530,750)
pun('%',800,pct,V=100,h=80)
def euro(p): C(p); p.bar(425,-50,400).bar(275,-50,400)
pun('€',590,euro,56,h=92)
def num(p): p.line((63,0),(63,700)); p.line((520,0),(520,700)); p.diag(63,665,520,35); q_=Pen(330,0,96,84,90); q_.ring(330,658,680,890); p.parts+=q_.parts; p.line((632,190),(938,190),V=90,h=90)
pun('№',940,num)
for sp,w in((' ',250),('\u00a0',250),('\u202f',130)): glyphs[sp]=(Polygon(),w)

def draw(g):
    pen=TTGlyphPen(None)
    for poly in ([] if g.is_empty else getattr(g,'geoms',[g])):
        if poly.area<30: continue
        poly=orient(poly.simplify(.35),-1)
        for ring in [poly.exterior,*poly.interiors]:
            pts=[(round(x),round(y_)) for x,y_ in ring.coords[:-1]]
            pts=[q_ for z,q_ in enumerate(pts) if q_!=pts[z-1]]
            if len(pts)<3: continue
            pen.moveTo(pts[0]); [pen.lineTo(q_) for q_ in pts[1:]]; pen.closePath()
    return pen.glyph()
name=lambda c:'uni%04X'%ord(c)
order=['.notdef']+[name(c) for c in glyphs]
nd=Pen(500,700,60,60,0); nd.line((30,30),(470,30),(470,670),(30,670),closed=True)
gl={'.notdef':draw(nd.geom())}|{name(c):draw(v[0]) for c,v in glyphs.items()}
fb=FontBuilder(1000,isTTF=True); fb.setupGlyphOrder(order); fb.setupCharacterMap({ord(c):name(c) for c in glyphs}); fb.setupGlyf(gl)
gt=fb.font['glyf']; fb.setupHorizontalMetrics({'.notdef':(560,30)}|{name(c):(v[1],getattr(gt[name(c)],'xMin',0) or 0) for c,v in glyphs.items()})
fb.setupHorizontalHeader(ascent=960,descent=-240)
fb.setupNameTable(dict(familyName='Garage Display',styleName='Bold',uniqueFontIdentifier='GarageDisplay-Bold-0.1',fullName='Garage Display Bold',psName='GarageDisplay-Bold',version='Version 0.100'))
fb.setupOS2(version=4,sTypoAscender=960,sTypoDescender=-240,sTypoLineGap=0,usWinAscent=1000,usWinDescent=260,sxHeight=XH,sCapHeight=CAP,usWeightClass=700,fsSelection=0x20|0x80); fb.setupPost()
fb.font['head'].macStyle=1
cl=lambda s:'['+' '.join(name(c) for c in s if c in glyphs)+']'
k=[('ГТТ'[0:2]+'T','аеосдлaeocąęóćёя',-62),('ГТTРPУ','.,',-95),('УЎYV','аеосдлaeoя',-30),('РP','аaдлАAДЛ',-28),('гтr','.,',-80),('гт','аоесдл',-22),('АAЛ','ТУЧTYV',-34),('ГТTУYVF','АAДЛ',-55),('ТУTYV','АA',-0),('LŁ','TYVТУ',-60),('кКЖжxхХ','оОсСoOеe',-18),('ьЬъЪ','тТчЧ',-30)]
seen=set(); rules=[]
for L_,R__,v in k:
    for x in dict.fromkeys(L_):
        rs=''.join(z for z in dict.fromkeys(R__) if (x,z) not in seen and z in glyphs and x in glyphs)
        for z in rs: seen.add((x,z))
        rules+= [f'pos {name(x)} {name(z)} {v};' for z in rs if v]
addOpenTypeFeaturesFromString(fb.font,'languagesystem DFLT dflt;languagesystem latn dflt;languagesystem cyrl dflt;feature kern {'+'\n'.join(rules)+'} kern;')
out=Path(__file__).resolve().parent
fb.save(out/'GarageDisplay-Bold.ttf'); fb.font.flavor='woff2'; fb.save(out/'GarageDisplay-Bold.woff2'); print(len(glyphs),'glyphs')
