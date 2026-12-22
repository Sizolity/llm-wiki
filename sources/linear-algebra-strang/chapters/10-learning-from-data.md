<!-- 来源: linear-algebra-strang.pdf | PDF 页: 381-410 | 第 10 章 从数据中学习（印刷页 370–399） | engine: OXR API -->

<!-- page 381 -->

# Chapter 10

# Learning from Data

# 10.1 Piecewise Linear Learning Functions

# 10.2 Creating and Experimenting

# 10.3 Mean, Variance, and Covariance

The training set for deep learning is a collection of inputs $v$ and the corresponding outputs $w$. Each input is a vector with $p$ components $v_{1}$ to $v_{p}$ (the “features” of that input). Each output is a vector with components $w_{1}$ to $w_{q}$ (the “classifiers” of that output). The form of the learning function $F(x,v)$ is chosen in advance to include “weights” $x$ so that $F(x,v)$ is very close to (or equal to) $w$.

With good training and good weights, the function $F$ can be applied to unseen test data $V$ from a statistically similar population. Success comes if $F(x,V)$ is close to the correct output $W$ from that test data—which the learning function $F$ has not seen.

Section 10.1 describes $\boldsymbol{F}(\boldsymbol{x},\boldsymbol{v})$ as a chain of $L$ functions $F_{L}(F_{L-1}(\ldots(F_{2}(F_{1})))$. Each function $F_{k}$ has its own weights $\boldsymbol{x}_{k}$. Those weights consist of a matrix $A_{k}$ and a vector $\boldsymbol{b}_{k}$. The input to $F_{k}$ is the output $\boldsymbol{v}_{k-1}$ from $F_{k-1}$. The linear part of $F_{k}$ uses the weights to form $A_{k}\boldsymbol{v}_{k-1}+\boldsymbol{b}_{k}$. To each component of this vector we apply a nonlinear “activation function”. A simple and successful choice is

$$
\mathrm{ReLU}(y)=\max(y,0)=\left\{\begin{array}{ll}y&\text{if }y\geq0\\0&\text{if }y\leq0\end{array}\right.
$$

By applying ReLU to each component of $A_{k}v_{k-1}+b_{k}$, we have $v_{k}=F_{k}(v_{k-1})$. This vector $v_{k}$ lies on layer $k$, and it is the input to the next function $F_{k+1}$ in the chain (with its own weights $A_{k+1}$ and $b_{k+1}$).

Notice that ReLU is a piecewise linear function (two pieces). Then each component of $v_{k}$ is also a piecewise linear function. Section 10.1 will attempt to count the pieces in the first function $v_{1}=F_{1}(v_{0})$ and in the chain of functions $v_{L}=F(v_{0})$. Section 10.2 describes (among other things) a wonderful website for experiments.

Page 385 includes a link to Python and Julia codes on math.mit.edu/linearalgebra.

<!-- page 382 -->

# Generalization: Why is Deep Learning So Effective on New Data?

A central question for deep learning is generalization. This refers to the behavior of a neural network on test data that it has not seen. If we construct a function $F(\boldsymbol{x},\boldsymbol{v})$ that successfully classifies the known training data $\boldsymbol{v}$, will $F$ continue to give correct results when $\boldsymbol{v}$ is outside the training set?

The answer must lie in the stochastic gradient descent algorithm (Chapter 9) that chooses weights. Those weights $x$ minimize a loss function $L(x,v)$ over the training data. The question is: Why do the computed weights do so well on the test data?

Often we have more free parameters in $x$ than data in $v$. In that case we can expect many sets of weights (many vectors $x$) to be equally accurate on the training set. Those weights could be good or bad. They could generalize well or poorly. Our algorithm chooses a particular $x$ and applies those weights to new test data $V$.

An unusual experiment produced unexpectedly positive results. The components of each input vector $v$ were randomly shuffled. So the individual features represented by $v$ suddenly had no meaning. Nevertheless the deep neural net learned those randomized samples. This random labeling of the training samples (the experiment has become famous) is described in arXiv:1611.03530.

# Patterns in Data

This part of the book is a great adventure—hopefully for the reader, certainly for the author, and it involves the whole science of thought and intelligence. You could call it Machine Learning (ML) or Artificial Intelligence (AI). Human intelligence created it (but we don’t fully understand what we have done). Out of some combination of ideas and failures, attempting at first to imitate the neurons in the brain, a successful approach has emerged to finding patterns in data.

What is important to understand about deep learning is that those data-fitting computations, of almost unprecedented size, are often heavily underdetermined. There are a great many points in the training data, but there can be far more weights to be computed in a deep network. The art of deep learning is to find, among many possible solutions, one that will generalize to new data.

It is a remarkable observation that learning on deep neural nets with many weights leads to a successful tradeoff: $F$ is accurate on the training set and the unseen test set. We depend on Chapter 9 for the key algorithm of stochastic gradient descent to compute good weights $x$ in the learning function $F(x,v)$.

<!-- page 383 -->

# 10.1 Piecewise Linear Learning Functions

Suppose one of the digits 0, 1, ..., 9 is drawn in a square. How does a person recognize which digit it is? That neuroscience question is not answered here. How can a computer recognize which digit it is? This is a machine learning question. Probably both answers begin with the same idea: Learn from examples.

So we start with $M$ different images (the training set). An image will be a set of $p$ small pixels—or a vector $\boldsymbol{v}=(v_{1},\ldots,v_{p})$. The component $v_{i}$ tells us the “grayscale” of the $i$th pixel in the image: how dark or light it is (or Red-Green-Blue for a color image). So we have $M$ images each with $p$ features: $M$ vectors $\boldsymbol{v}$ in $p$-dimensional space. For every $\boldsymbol{v}$ in that training set we know the digit it represents.

In a way, we know a function. We have $M$ inputs in $\mathbf{R}^{p}$ each with an output from 0 to 9. But we don’t have a “rule”. We are helpless with a new input. Machine learning proposes to create a rule that succeeds on (most of) the training images. But “succeed” means much more than that: The rule should give the correct digit for a much wider set of test images, taken from the same population. This essential requirement is called generalization.

What form shall the rule take? Here we meet the fundamental question. Our first answer might be: $F(\boldsymbol{v})$ could be a linear function from $\mathbf{R}^{p}$ to $\mathbf{R}^{10}$ (a 10 by $p$ matrix). The $M$ inputs $\boldsymbol{v}$ would be vectors with $p$ features each, from the samples in the training set. The 10 outputs would be probabilities of the numbers 0 to 9.

The difficulty is : Linearity is far too limited. Artistically, two zeros could make an 8. Images don’t add. In recognizing faces instead of numbers, we will need a lot of pixels—and the input-output rule from $F$ is nowhere near linear.

Artificial intelligence languished for a generation, waiting for new ideas. There is no claim that the absolutely best class of functions has now been found. That class needs to allow a great many parameters (called weights). And it must remain feasible to compute all those weights (in a reasonable time) from knowledge of the training set.

The choice that has succeeded beyond expectation—and has turned shallow learning into deep learning—is Continuous Piecewise Linear (CPL) functions. Linear for simplicity, continuous to model an unknown but reasonable rule, and piecewise to achieve the nonlinearity that is an absolute requirement for real images and data.

This leaves the crucial question of computability. What parameters will quickly describe a large family of CPL functions? In approximating differential equations, finite elements start with a triangular mesh. But specifying many individual nodes in $\mathbf{R}^{p}$ is expensive. Much better if those nodes are the intersections of a smaller number of lines (or hyperplanes). Please know that a regular grid is too simple.

Here is a first construction of a piecewise linear function of the data vector $v$. Choose a matrix $A_{1}$ and vector $b_{1}$. Then set to zero (this is the nonlinear ReLU step) all negative components of $A_{1}v+b_{1}$. Then multiply by a matrix $A_{2}$ to produce 10 outputs in $w=F(v)=A_{2}(\text{ReLU}(A_{1}v+b))$. That vector ReLU ($A_{1}v+b$) forms a “hidden layer” between the input $v$ and the output $w$ in Figure 10.1.

<!-- page 384 -->

![](../images/aa483fe2027369f8ed1ed01e.png)

*Figure 10.1: Step $k$ to layer $\boldsymbol{v}_{k}$ has three parts: $\boldsymbol{v}_{k}=F_{k}(\boldsymbol{v}_{k-1})=\text{ReLU}(A_{k}\boldsymbol{v}_{k-1}+\boldsymbol{b}_{k})$
1 Multiply $A_{k}\boldsymbol{v}_{k-1}$ ($p_{k}$ rows) 2 Add vector $\boldsymbol{b}_{k}$ 3 Apply ReLU to each component*

The ReLU function produces two linear pieces: either output = input (if input ≥ 0) or output = zero (if input ≤ 0). Originally, a smooth curve like $1/(1+e^{-x})$ was expected to help in optimizing the weights $A_{1}$, $b_{1}$, $A_{2}$. That assumption proved to be wrong.

The graph of each component of ReLU$(A_{1}\boldsymbol{v}+\boldsymbol{b}_{1})$ has two halfplanes (one is flat, from the zeros where $A_{1}\boldsymbol{v}+\boldsymbol{b}_{1}$ is negative). If $A_{1}$ is $p_{1}$ by $p_{0}$, the input space is sliced by $p_{1}$ hyperplanes into $r$ pieces. We can count those pieces ! This measures the “expressivity” of the function $F_{1}$. The count in this section is a sum of binomial coefficients $p!/n!(p-n)!$

$$
r(\boldsymbol{p_{1}},\boldsymbol{p_{0}})=\begin{pmatrix}\boldsymbol{p_{1}}\\0\end{pmatrix}+\begin{pmatrix}\boldsymbol{p_{1}}\\1\end{pmatrix}+\cdots+\begin{pmatrix}\boldsymbol{p_{1}}\\\boldsymbol{p_{0}}\end{pmatrix}\text{ linear pieces of }\ F_{1}(\boldsymbol{v}_{0})
$$

This number gives an impression of the graph of $F_{1}$—a mosaic of $r$ flat pieces. But our function is not yet sufficiently expressive, and one more idea is needed: add more layers.

Here is the indispensable ingredient in the learning function $F$. The best way to create complex functions from simple functions is by composition. Each $F_{k}$ uses $A_{k}$ and $b_{k}$ followed by the nonlinear ReLU : $F_{k}(v)=\text{ReLU}(A_{k}v+b_{k})$. The composition of $L$ functions is the chain $F(v)=F_{L}(F_{L-1}(\ldots F_{2}(F_{1}(v))))$. We have $L-1$ hidden layers before the final output layer. The network becomes “deeper” as $L$ increases.

The great optimization problem of deep learning is to compute weights $A_{k}$ and $\boldsymbol{b}_{k}$ that will make the outputs $F(\boldsymbol{v})$ nearly correct—close to the digit $\boldsymbol{w}(\boldsymbol{v})$ that the image $\boldsymbol{v}$ represents. This problem of minimizing some measure of $F(\boldsymbol{v})-\boldsymbol{w}$ is solved by following a gradient downhill. The gradient of this complicated function is computed by backpropagation—the workhorse of deep learning that executes the chain rule.

A historic competition in 2012 was to identify the 1.2 million images collected in ImageNet. The breakthrough neural network in AlexNet had 60 million weights. Its accuracy (after 5 days of stochastic gradient descent) cut in half the next best error rate. Deep learning had arrived.

Our goal here was to identify continuous piecewise linear functions as powerful approximators. That family is also convenient—closed under addition $F+G$ and maximization $\max(F,G)$ and composition $F(G)$. The magic is that the learning function gives accurate results on images $v$ that $F$ has never seen.

<!-- page 385 -->

# The Construction of Deep Neural Networks

Deep neural networks have evolved into a major force in machine learning. Step by step, the structure of the network has become more resilient and powerful—and more easily adapted to new applications. One way to begin is to describe essential pieces in the structure. Those pieces come together into a learning function $F(x,v)$ with weights $x$ that capture information from the training data $v$—to prepare for use with new test data.

Here are important steps in creating that function $F$:

1 Key operation Composition $F(x,v)=F_{3}(F_{2}(F_{1}(v)))$

2 Key rule Chain rule for x-derivatives of $F$

3 Key algorithm Stochastic gradient descent to find the best weights $x$

4 Key subroutine Backpropagation to execute the chain rule

5 Key nonlinearity $\mathrm{ReLU}(y)=\max(y,0)=\mathrm{ramp\ function}$

Our first step is to describe the pieces $F_{1},F_{2},F_{3},\ldots$ for one layer of neurons at a time. The weights $x$ that connect the layers $v$ are optimized in creating $F$. The vector $v=v_{0}$ comes from the training set, and the function $F_{k}$ produces the vector $v_{k}$ at layer $k$. The whole success is to build the power of $F$ from those pieces $F_{k}$ in equation (1).

# $F_{k}$ is a Piecewise Linear Function of $v_{k-1}$

The input to $F_{k}$ is a vector $v_{k-1}$ of length $p_{k-1}$. The output is a vector $v_{k}$ of length $p_{k}$, ready for input to $F_{k+1}$. This function $F_{k}$ has two parts, first linear and then nonlinear:

1. The linear part of $F_{k}$ yields $A_{k}v_{k-1}+b_{k}$ (that bias vector $b_{k}$ makes this "affine")

2. A fixed nonlinear function like ReLU is applied to each component of $A_{k}v_{k-1}+b_{k}$

$$
v_{k}=F_{k}(v_{k-1})=\operatorname{ReLU}(A_{k}v_{k-1}+b_{k})\tag{1}
$$

The training data for each sample is in a feature vector $v_{0}$. The matrix $A_{k}$ has shape $p_{k}$ by $p_{k-1}$. The column vector $b_{k}$ has $p_{k}$ components. These $A_{k}$ and $b_{k}$ are weights constructed by the optimization algorithm. Frequently stochastic gradient descent computes optimal weights $x=(A_{1},b_{1},\ldots,A_{L},b_{L})$ in the central computation of deep learning. It relies on backpropagation to find the $x$-derivatives of $F$, to solve $\nabla F=0$.

The activation function ReLU$(y)=\max(y,0)$ gives flexibility and adaptability. Linear steps alone were of limited power and ultimately they were unsuccessful.
ReLU is applied to every “neuron” in every internal layer. There are $p_{k}$ neurons in layer k, containing the $p_{k}$ outputs from $A_{k}\boldsymbol{v}_{k-1}+\boldsymbol{b}_{k}$. Notice that ReLU itself is continuous and piecewise linear, as its graph shows. (The graph is just a ramp with slopes 0 and 1. Its derivative is the usual step function.) When we choose ReLU, the composite function $\boldsymbol{F}=F_{L}\cdot\cdot\cdot(F_{2}(F_{1}(\boldsymbol{v})))$ has an important and attractive property:

The learning function $F$ is continuous and piecewise linear in $v$.

<!-- page 386 -->

# One Internal Layer ($L=2$)

Suppose we have measured $p_{0}=3$ features of one sample in the training set. Those features are the 3 components of the input vector $v=v_{0}$. Then the first function $F_{1}$ in the chain multiplies $v_{0}$ by a matrix $A_{1}$ and adds an offset vector $b_{1}$ (bias vector). If $A_{1}$ is 4 by 3 and the vector $b_{1}$ is 4 by 1, we have $p_{1}=4$ components of $A_{1}v_{0}+b_{1}$.

That step found 4 combinations of the 3 original features in $v=v_{0}$. The 12 weights in Figure 10.1 were optimized over many feature vectors $v_{0}$ in the training set, to choose a 4 by 3 matrix (and a 4 by 1 bias vector) that would find 4 insightful combinations.

The final step to reach $v_{1}$ is to apply the nonlinear “activation function” to each of the 4 components of $A_{1}v_{0}+b_{1}$. Historically, the graph of that nonlinear function was often given by a smooth “$S$-curve”. Particular choices then and now are in Figure 10.2.

![](../images/88c6e3fc9d6043d74677e68f.png)

*Figure 10.2: The Rectified Linear Unit and a sigmoid option for nonlinearity.*

Previously it was thought that a sudden change of slope would be dangerous and possibly unstable. But large scale numerical experiments indicated otherwise! A better result was achieved by the ramp function $\text{ReLU}(y)=\max(y,0)$. We will work with ReLU:

Substitute $A_{1}v_{0}+b_{1}$ into ReLU to find $v_{1}$ $(v_{1})_{k}=\max((A_{1}v_{0}+b_{1})_{k},0)$. (2)

Now we have the components of $v_{1}$ at the four “neurons” in layer 1. The input layer held the three components of this particular sample of training data. We may have thousands or millions of samples. The optimization algorithm found $A_{1}$ and $b_{1}$, usually by stochastic gradient descent using backpropagation to compute gradients of the overall loss.

Suppose our neural net is shallow instead of deep. It only has this first layer of 4 neurons. Then the final step will multiply the 4-component vector $v_{1}$ by a 1 by 4 matrix $A_{2}$ (a row vector). It can add a single number $b_{2}$ to reach the value $v_{2}=A_{2}v_{1}+b_{2}$. The nonlinear function ReLU is not applied to the output.

```
Overall we compute $v_{2}=F(x,v_{0})$ for each feature vector $v_{0}$ in the training set.
The steps are $v_{2}=A_{2}v_{1}+b_{2}=A_{2}(\text{ReLU}(A_{1}v_{0}+b_{1}))+b_{2}=F(x,v_{0})$.
```

Overall we compute $v_{2}=F(x,v_{0})$ for each feature vector $v_{0}$ in the training set. The steps are $v_{2}=A_{2}v_{1}+b_{2}=A_{2}(\text{ReLU}(A_{1}v_{0}+b_{1}))+b_{2}=F(x,v_{0})$.

(3)

<!-- page 387 -->

The goal in optimizing $x=(A_{1},b_{1},A_{2},b_{2})$ is that the output values $v_{\ell}=v_{2}$ at the last layer $\ell=2$ should correctly capture the important features of the training data $v_{0}$.

For a classification problem each sample $v_{0}$ of the training data is assigned 1 or -1. We want the output $v_{2}$ to have that correct sign (most of the time). For a regression problem we use the numerical value (not just the sign) of $v_{2}$. We do not choose enough weights $A_{k}$ and $b_{k}$ to get every sample correct. And we do not necessarily want to! Overfitting the training data could give erratic results when $F$ is applied to new and unknown test data.

Depending on our choice of loss function $L(x,v_{2})$ to minimize, this can be least squares or entropy minimization: "square loss" or "cross-entropy loss".

Our hope is that the function $F$ has learned the data. This is machine learning. We want a balance where the function $F$ has learned what is important in recognizing dog versus cat—or identifying an oncoming car versus a turning car.

Machine learning doesn’t aim to capture every detail of the numbers 0, 1, 2 …, 9. It just aims to capture enough information to decide correctly which number it is.

# The Graph of the Learning Function $F(v)$

The graph of $F(\boldsymbol{v})$ is a surface made up of many, many flat pieces—they are planes or hyperplanes that fit together along all the folds where ReLU gives a change of slope. This is like origami except that this graph has flat pieces going to infinity. And the graph might not be in $\mathbf{R}^{3}$—the feature vector $\boldsymbol{v}=\boldsymbol{v}_{0}$ has $p_{0}$ components.

Part of the mathematics of deep learning is to estimate the number of flat pieces and to visualize how they fit into one piecewise linear surface. That estimate comes after an example of a neural net with one internal layer. Each feature vector $v_{0}$ contains $p_{0}$ measurements like height, weight, age of a sample in the training set.

In the example, $F$ had three inputs in $\boldsymbol{v}_{0}$ and one output $\boldsymbol{v}_{2}$. Its graph will be a piecewise flat surface in 4-dimensional space. The height of the graph is $\boldsymbol{v}_{2}=F(\boldsymbol{v}_{0})$, over the point $\boldsymbol{v}_{0}$ in 3-dimensional space. Limitations of space in the book (and severe limitations of imagination in the author) prevent us from drawing that graph in $\mathbf{R}^{4}$. Nevertheless we can try to count the flat pieces, based on 3 inputs and 4 neurons and 1 output.

Note 1 With only m = 2 inputs (2 features for each training sample) the graph of F is a surface in 3D. We can attempt to describe it.

Note 2 You actually see points on the graph of $F$ when you run examples on playground.tensorflow.org. It is pictured in Section 10.2.

That website offers four options for the training set of points $v_{0}$. You choose the number of layers and neurons. Please choose the ReLU activation function ! Then the program counts epochs as gradient descent optimizes the weights. (An epoch sees all samples on average once.) If you have allowed enough layers and neurons to correctly classify the blue and orange training samples, you will see a polygon separating them. That polygon shows where $F=0$. It is the cross-section of the graph of $F(v)$ at height zero.

<!-- page 388 -->

We will discuss experiments on this playground.tensorflow.org site in Section 10.2.

# Important Note : Fully Connected versus Convolutional

We don't want to mislead the reader. Those "fully connected" nets are often not the most effective. If the weights around one pixel in an image can be repeated around all pixels (why not?), then one row of $A$ is all we need. The row can assign zero weights to faraway pixels. Local convolutional neural nets (CNN's) are also described in Section 10.2.

You will see that the count grows exponentially with the number of neurons and layers. That is a useful insight into the power of deep learning. We badly need insight because the size and depth of the neural network make it difficult to visualize in full detail.

# Counting Flat Pieces in the Graph : One Internal Layer

It is easy to count entries in the weight matrices $A_{k}$ and the bias vectors $b_{k}$. Those numbers determine the function $F$. But it is far more interesting to count the number of flat pieces in the graph of $F$. This number measures the expressivity of the neural network. $F(x,v)$ is a more complicated function than we fully understand (at least so far). The system is deciding and acting on its own, without explicit approval of its “thinking”. For driverless cars we will see the consequences fairly soon.

Suppose $v_{0}$ has $p_{0}$ components and $A_{1}v_{0}+b_{1}$ has $p_{1}$ components. We have $p_{1}$ functions of $v_{0}$. Each of those linear functions is zero along a hyperplane (dimension $p_{0}-1$). When we apply ReLU to that linear function it becomes piecewise linear, with a fold along that hyperplane. On one side of the fold its graph is sloping, on the other side the function changes from negative to zero.

Then the next matrix $A_{2}$ combines those $p_{1}$ piecewise linear functions of $v_{0}$, so we now have folds along $p_{1}$ different hyperplanes. This describes each piecewise linear component of the next layer $A_{2}(\text{ReLU}(A_{1}v_{0}+b_{1}))$ in the typical case.

You could think of $p_{1}$ straight folds in the plane (the folds are actually along $p_{1}$ hyperplanes in $p_{0}$-dimensional space). The first fold separates the plane in two pieces. The next fold from ReLU will leave us with four pieces. The third fold is more difficult to visualize, but Figure 10.3 will show that there are seven (not eight) pieces.

In combinatorial theory, we have a hyperplane arrangement—and a theorem of Tom Zaslavsky counts the pieces. The proof is presented in Richard Stanley’s great textbook on Enumerative Combinatorics (2001). But that theorem is more complicated than we need, because it allows the fold lines to meet in all possible ways. Our task is simpler because we assume that the fold lines are in “general position”. For this case we now apply the neat counting argument given by Raghu, Poole, Kleinberg, Gangul, and Dickstein: On the Expressive Power of Deep Neural Networks, arXiv : 1606.05336.

<!-- page 389 -->

Theorem Suppose the graph of $F(v)$ has folds along $p_{1}$ hyperplanes. Those come from $p_{1}$ linear equations $a_{i}^{\mathrm{T}}v+b_{i}=0$, in other words from ReLU at $p_{1}$ neurons. If $v$ has $p_{0}$ components, then the $p_{1}$ folds produce $r$ linear regions in $F(v)$:

$$
r(p_{1},p_{0})=\begin{pmatrix}p_{1}\\0\end{pmatrix}+\begin{pmatrix}p_{1}\\1\end{pmatrix}+\cdots+\begin{pmatrix}p_{1}\\p_{0}\end{pmatrix}\tag{4}
$$

These binomial coefficients are

$$
\left(\begin{array}{l}\boldsymbol{p_{1}}\\\boldsymbol{i}\end{array}\right)=\frac{p_{1}!}{i!(p_{1}-i)!}\quad\text{with }0!=1\text{ and }\left(\begin{array}{l}\boldsymbol{p_{1}}\\\boldsymbol{0}\end{array}\right)=1\text{ and }\left(\begin{array}{l}\boldsymbol{p_{1}}\\\boldsymbol{i}\end{array}\right)=0\text{ for }i>p_{1}.
$$

Example The function $F(x,y,z)=\mathrm{ReLU}(x)+\mathrm{ReLU}(y)+\mathrm{ReLU}(z)$ has 3 folds along the 3 planes $x=0,y=0,z=0$. Those planes divide $\mathbf{R}^{3}$ into $r(3,3)=8$ pieces where $F=x+y+z$ and $x+z$ and $x$ and 0 (and 4 more). Adding $\mathrm{ReLU}(x+y+z-1)$ gives a fourth fold and $r(4,3)=15$ pieces of $\mathbf{R}^{3}$. Not 16 because the new fold plane $x+y+z=1$ does not meet the 8th original piece where $x<0,y<0,z<0$.

George Polya’s famous YouTube video Let Us Teach Guessing cut a cake by 5 planes. He helps the class to find $r(5,3)=26$ pieces. Our cakes can be high-dimensional.

One hyperplane in $\mathbf{R}^{m}$ produces $\begin{pmatrix}1\\0\end{pmatrix}+\begin{pmatrix}1\\1\end{pmatrix}=2$ regions. And 2 hyperplanes will produce $r(2,p_{0})=1+2+1=4$ regions provided $p_{0}>1$. When $p_{0}=1$ we have two folds in a line, which only separates the line into $r(2,1)=3$ pieces.

The count $r$ of linear pieces will follow from the recursive formula

$$
\boldsymbol{r}(p_{1},p_{0})=\boldsymbol{r}(p_{1}-1,p_{0})+\boldsymbol{r}(p_{1}-1,p_{0}-1).\tag{5}
$$

To understand that recursion, start with $p_{1}-1$ hyperplanes and $\boldsymbol{r}(p_{1}-1,p_{0})$ regions. Add one more hyperplane $H$ (dimension $p_{0}-1$). The established $p_{1}-1$ hyperplanes cut $H$ into $\boldsymbol{r}(p_{1}-1,p_{0}-1)$ regions. Each of those pieces of $H$ divides one existing region into two, adding $\boldsymbol{r}(p_{1}-1,p_{0}-1)$ regions to the original $\boldsymbol{r}(p_{1}-1,p_{0})$; see Figure 10.3. So the recursion is correct, and we now apply equation (5) to compute $\boldsymbol{r}(p_{1},p_{0})$.

The count starts at $r(1,0)=r(0,1)=1$. Then (4) is proved by induction on $p_{1}+p_{0}$:

$$
\begin{aligned}r(p_{1}-1,p_{0})+r(p_{1}-1,p_{0}-1)&=\sum_{0}^{p_0}\binom{p_{1}-1}{i}+\sum_{0}^{p_0-1}\binom{p_{1}-1}{i}\\&=\binom{p_{1}-1}{0}+\sum_{0}^{p_0-1}\left[\binom{p_{1}-1}{i}+\binom{p_{1}-1}{i+1}\right]\\&=\binom{p_{1}}{0}+\sum_{0}^{p_0-1}\binom{p_{1}}{i+1}=\sum_{0}^{p_0}\binom{p_{1}}{i}.\end{aligned}\tag{6}
$$

The two terms in brackets (second line) became one term because of a useful identity:

$$
\begin{pmatrix}p_{1}-1\\i\end{pmatrix}+\begin{pmatrix}p_{1}-1\\i+1\end{pmatrix}=\begin{pmatrix}p_{1}\\i+1\end{pmatrix}\quad\text{and the induction is complete.}\tag{7}
$$

<!-- page 390 -->

Mike Giles suggested Figure 10.3 to show the effect of the last hyperplane $H$.

![](../images/4b0de1cd580e101df8cb5ed0.png)

![](../images/4ef95763bafc0e92cf179700.png)

```
Start with 2 folds
$r(2,2)=4$ pieces 1, 2, 3, 4
New fold $H$ creates
$r(2,1)=3$ new pieces 1b, 2b, 3b
Total $r(3,2)=7$ pieces
```

*Figure 10.3: The $r(2,1)=3$ pieces of $H$ create 3 new regions. Then the count becomes $r(3,2)=4+3=7$ flat regions in the continuous piecewise linear surface $v_{2}=F(v_{0})$. A fourth fold will cross all 3 existing folds and create 4 new regions, so $r(4,2)=11$.*

# Flat Pieces of $F(v)$ with More Hidden Layers

Counting the linear pieces of $F(\boldsymbol{v})$ is much harder with 2 internal layers in the network. Again $\boldsymbol{v}_{0}$ and $\boldsymbol{v}_{1}$ have $p_{0}$ and $p_{1}$ components. Now $A_{2}\boldsymbol{v}_{1}+\boldsymbol{b}_{2}$ will have $p_{2}$ components before ReLU. Each one is like the function $F$ for one layer, described above. Then application of ReLU will create new folds in its graph. Those folds are along the lines where a component of $A_{2}\boldsymbol{v}_{1}+\boldsymbol{b}_{2}$ is zero.

Remember that each component of $A_{2}v_{1}+b_{2}$ is piecewise linear, not linear. So it crosses zero (if it does) along a piecewise linear surface, not a hyperplane. The straight lines in Figure 10.3 for the folds in $v_{1}$ will only be piecewise straight for the folds in $v_{2}$. So the count becomes variable, depending on the details of $v_{0}$, $A_{1}$, $b_{1}$, $A_{2}$, and $b_{2}$.

Still we can estimate the number of linear pieces. We have $p_{2}$ piecewise straight lines (or piecewise hyperplanes) from $p_{2}$ ReLU’s at the second hidden layer. If those lines were actually straight, we would have a total of $p_{1}+p_{2}$ folds in each component of $\boldsymbol{v}_{3}=\boldsymbol{F}(\boldsymbol{v}_{0})$. Then the formula (4) to count the pieces would have $p_{1}+p_{2}$ in place of $p_{1}$. This estimate is confirmed by Hanin and Rolnick (arXiv: 1906.00904). So the count of neurons, not layers and depth, decides the number of linear pieces in $F(\boldsymbol{x},\boldsymbol{v})$.

Boris Hanin has shown that the depth-width ratio $L/W$ is critical for neural nets.

The “chain” or “composition” of $F_{k}$’s would simply represent matrix multiplication if all our functions were linear: $F_{k}(\boldsymbol{v})=A_{k}\boldsymbol{v}$. Then $F_{3}(\boldsymbol{v}_{0})=A_{3}A_{2}A_{1}\boldsymbol{v}_{0}$: just one matrix. For nonlinear $F_{k}$ the meaning is the same: Compute $\boldsymbol{v}_{1}=F_{1}(\boldsymbol{v}_{0})$, then $\boldsymbol{v}_{2}=F_{2}(\boldsymbol{v}_{1})$, and finally $\boldsymbol{v}_{3}=F_{3}(\boldsymbol{v}_{2})$. This operation of composition $\boldsymbol{F}_{3}(\boldsymbol{F}_{2}(\boldsymbol{F}_{1}(\boldsymbol{v}_{0})))$ is far more powerful in creating functions than addition or multiplication.

# Dropout

Dropout is the removal of randomly selected neurons in the network. Those are components of the input layer $v_{0}$ or of hidden layers $v_{n}$ before the output layer $v_{L}$. All weights in the $A$'s and $b$'s connected to those dropped neurons disappear from the net. Typically hidden layer neurons might be given probability $p=0.5$ of surviving, and input components might have $p\geq0.8$. The main objective of random dropout is to avoid overfitting. It is an inexpensive averaging method compared to combining predictions from many networks.

<!-- page 391 -->

# Problem Set 10.1

1 In the example $F=\text{ReLU}(x)+\text{ReLU}(y)+\text{ReLU}(z)$ that follows formula (4) for $r$, suppose the 4th fold comes from $\text{ReLU}(x+y+z)$. Its fold plane $x+y+z=0$ now meets the 3 original fold planes $x=0,y=0,z=0$ at a single point $(0,0,0)$—an exceptional case. Describe the 12 (not 15) linear pieces of $G=\text{sum}$ of these four ReLU's.

2 Suppose we have $m=2$ inputs and $N$ neurons on a hidden layer, so $F(x,y)$ is a linear combination of $N$ ReLU's. Write out the formula for $r(N,2)$ to show that the count of linear pieces of $F$ has leading term $\frac{1}{2}N^{2}$.

3 Suppose we have $N=18$ lines in a plane. If 9 are vertical and 9 are horizontal, how many pieces of the plane? Compare with $r(18,2)$ when the lines are in general position and no three lines meet.

4 What weight matrix $A_{1}$ and bias vector $b_{1}$ will produce ReLU$(x+2y-4)$ and ReLU$(3x-y+1)$ and ReLU$(2x+5y-6)$ as the $N=3$ components of the first hidden layer? (The input layer has 2 components $x$ and $y$.) If the output $w$ is the sum of those three ReLU's, how many pieces in $w(x,y)$?

5 Folding a line four times gives $r(4,1)=5$ pieces. Folding a plane four times gives $r(4,2)=11$ pieces. According to formula (4), how many flat subsets come from folding $\mathbf{R}^{3}$ four times? The flat subsets of $\mathbf{R}^{3}$ meet at 2D planes (like a door frame).

7 In Figure 10.3, one more fold will produce 11 flat pieces in the graph of $z=F(x,y)$. Check that formula (4) gives $r(4,2)=11$. How many pieces after five folds?

8 Explain with words or show with graphs why each of these statements about Continuous Piecewise Linear functions (CPL functions) is true :

M The maximum $M(x,y)$ of two CPL functions $F_{1}(x,y)$ and $F_{2}(x,y)$ is CPL.
S The sum $S(x,y)$ of two CPL functions $F_{1}(x,y)$ and $F_{2}(x,y)$ is CPL.
C If the one-variable functions $y=F_{1}(x)$ and $z=F_{2}(y)$ are CPL,
so is the composition $C(x)=z=F_{2}(F_{1}(x))$.

9 How many weights and biases are in a network with $p_{0}=4$ inputs in each feature vector $v_{0}$ and N = 6 neurons on each of the 3 hidden layers? How many activation functions (ReLU) are in this network, before the final output?
10 What is the smallest number of pieces that 20 fold lines can produce in a plane?
11 How many pieces are produced from 10 vertical and 10 horizontal folds?
12 What is the maximum number of pieces from 20 fold lines in a plane?

<!-- page 392 -->

# 10.2 Creating and Experimenting

# playground.tensorflow.org

This section begins with a website that beautifully illustrates deep learning. Layers can be added or removed; so can nodes (neurons) on each layer. Four examples are open for experiment—three are relatively easy and the fourth is not. This educational website came from Daniel Smilkov at Google, and it is highly recommended for simplicity and clarity.

Here is the picture that appears when you go to playground.tensorflow.org. We have added names in bold letters for the decisions to be made by the user, including

1 The number of layers and nodes (neurons) on each layer—not really hidden

2 The “learning rate” to control the stepsize in gradient descent (try .003)

3 The nonlinear activation (ReLU is recommended) applied at each node

4 The batch size (1 or more) and regularization in stochastic gradient descent

5 A choice of four sets of training data (three easy and one with difficult spirals)

![](../images/597203e571c52114f3b7cca6.png)

When you choose an example and press ‘Start’, the system begins to cycle through the blue and orange data points—aiming to create weights in a learning function $F$ that classifies those points correctly. Heavier curves between nodes indicate greater weights.
Each cycle is an epoch. You could start with the first two features $x_{1}$ and $x_{2}$ (the position of every data point). The output on the right shows the loss function approaching a minimum (hopefully near zero). And you see how $F$ is separating the blue and orange points more or less correctly. The separator is a white line where $F=0$.

The Problem Set suggests additional experiments. Dataset 4 needs more neurons!

<!-- page 393 -->

# Generalization and Double Descent

Here is a big question about deep learning: Why does it succeed so well? And why does it sometimes fail (as in the playground website)? Success is measured by computing the matrix weights $x$ so that the function $F(x,v)$ is accurate for the training data $v$—and then applying $F$ to new test data $V$. Often but not always the results are good. The output $F(x,V)$ is accurate, with weights that were chosen for the $v$'s. Without help, the system has generalized to the new data.

This success needs explanation, which has begin to come. For linear problems, the classical test is “stability” of the approximation. Small changes of input bring only small changes of output. But our $F$ is emphatically nonlinear as we add new data.

Statistics has issued a strong warning against overfitting the data. In a typical example of least squares, the results become less stable as the number $n$ of fitting parameters approaches the number $m$ of fitted data. But our $F$ is a nonlinear function of the data. Experiments are needed to point the way.

![](../images/c78472c96b789939707d805e.png)

*Figure 10.4: This is Belkin’s double descent curve (arXiv 2003.00307). It shows the test error going down as $n$ increases, and then up for overfitting. The surprise is that the error goes back down for $n>m$. Among many solutions, a good one is chosen.*

The least squares error curve has “double descent”. As $n$ comes close to $m$, the error increases as expected. At $n=m$ we are fitting the $m$ data points too tightly. Small errors are amplified. But for $n$ increasing beyond $m$, the error decreases again. We would seem to be overfitting but when we choose the minimum norm solution, with no component in the nullspace of $A$, the accuracy improves and the error curve begins another descent.

Belkin has led the analysis (still evolving) of this phenomenon.

<!-- page 394 -->

# Convolutional Neural Nets : Sharing the Weights

Up to now, the weight matrices $A_{k}$ between layers of the neural net have been “dense”. All entries in $A_{k}$ were independent parameters. Our object was to fit the data as closely as possible, using every entry in $A_{k}$ as an available parameter.

But for some input data (like images), this process is too expensive. An image has too many pixels and their interdependence is far from random. Nearby pixels are highly correlated. Distant pixels are weakly correlated. By restricting the weight matrices $A_{k}$, the training is faster and much more efficient. Convolutional nets were an important idea.

The restriction to local convolution matrices is successful in many problems. A convolution applies the same weights around each point in the image. It is shift invariant. And the convolution is local if the weight applied to all faraway pixels is zero. In signal processing, these are band matrices with constant diagonals: known as “filters” or “Toeplitz matrices”. In image processing (2-dimensional, with column vectors $A,B,C$), the local convolution might have $3^{2}=9$ free parameters in $A,B,C$ to be repeated around every point.

Filter in 1D
=
Toeplitz matrix $\left[\begin{array}{cccc}a&b&c&&\\&a&b&c&&\\&&a&b&c&\\&&&a&b&c\end{array}\right]$
Filter in 2D
=
Block Toeplitz matrix $\left[\begin{array}{cccc}A&B&C&&\\&A&B&C&&\\&&A&B&C&\\&&&A&B&C\end{array}\right]$

*Figure 10.5: 2D convolutions replace a row of 3 weights by a square $ABC$ of 9 weights.*

# Max-pooling

Multiply the previous layer $v$ by $A$, as before. Then from each even-odd pair of outputs like components 2 and 3 of $Av+b$, keep the maximum. Please notice right away: Max-pooling is simple and fast, but taking the maximum is not a linear operation. It is a fast route to dimension reduction, and it may also reduce the danger of overfitting.

For an image (a 2-dimensional signal) we might use max-pooling over 2 by 2 squares of pixels. Each dimension is reduced by 2, The image dimension is reduced by 4. This speeds up the training, when the number of neurons on a hidden layer is divided by 4.

Normally a max-pooling step is given its own separate place in the overall architecture of the neural net. A part of that architecture might look like this :

![](../images/39780113953abbac7d5407f4.png)

<!-- page 395 -->

# Four Big Successes of Deep Learning

One day there will be a proper history of this subject—the ups and downs, successes and failures, and the ideas that made successes out of the failures. Here I report on two great achievements of the DeepMind team in London, plus a success with language translation and a new code that can specially affect students: by solving all your Problem Sets!

1 AlphaGo Zero’s neural network was trained using TensorFlow. At the start it knew nothing about Go beyond the rules. It only saw the stones on the board. The key was reinforcement learning, playing 4.9 million games against itself. By evaluating the strength of each position, it developed the skills required to beat top humans (The earlier AlphaGo took months of training to achieve the same level.)

2 AlphaFold was named the Scientific Breakthrough of the Year in 2021. It predicts the 3D structure of millions of proteins. Knowledge of that structure had been a serious bottleneck in drug discovery, and AlphaFold predicts the fine details of a protein with phenomenal accuracy. This work (by many authors at DeepMind) ought to be a candidate for a Nobel Prize.

Demis Hassabis founded DeepMind in 2010 and remains the CEO. He spoke in 2022 about the big problem of understanding intelligence, and the specific problem of protein structure. I think you would enjoy his lecture on cbmm.mit.edu/video/using-ai-accelerate-scientific-discovery.

3 GoogleTranslate Language translation is a perfect example of the Golden Rule of Machine Learning: Don't code every grammatical rule and exception. Let the computer discover the rules. If you are teaching your friend a game, just start to play.

In a way, that is the whole principle of machine learning. Start with a training set, not a learning function. It is examples that produce the function. For language translation just as for chess and Go, the system will learn what it needs to know.

4 A Neural Network Solves, Explains, and Generates University Math Problems This network can understand and solve typical problems in math homeworks—over a wide range of courses. What will become of Problem Sets? The code is automatically synthesized using OpenAI’s Codex transformer in a highly original way.

Iddo Drori led a large team to a code that far surpasses its competitors—the problem was recognized and he found a solution. The paper is found at arXiv:2112.15594. It appeared in PNAS: Proceedings of the National Academy of Sciences (2022).

By chance, the first test examples came from the Fifth Edition of the textbook you are reading. Linear algebra was first ! Now the examples come from a whole range of college math courses. At this moment, the authors don’t know the eventual effect on teaching mathematics. I have no idea—but Problem Sets won’t be the same !

<!-- page 396 -->

# Problem Set 10.2

Problems 1–2 use the blue ball, orange ring example on playground.tensorflow.org. When learning succeeds, a white polygon separates blue from orange in the figure.

1 Does learning succeed for $N=4$ neurons? What is the count $r(N,2)$ of flat pieces in $F(v)$? The white polygon shows where flat pieces in the graph of $F(v)$ change sign as they go through the base plane $z=0$. How many sides in the polygon?

2 Reduce to $N=3$ neurons in one layer. Does $F$ still separate blue from orange? How many flat pieces $r(3,2)$ in $F(\boldsymbol{v})$? Reduce further to $N=2$.

3 Example 2 has blue and orange in two quadrants each. With one layer, do $N=3$ neurons and even $N=2$ neurons classify that training data correctly? How many flat pieces are needed for success? Describe the unusual graph of $F(v)$ when $N=2$.

4 Example 4 with blue and orange spirals is much more difficult! With one hidden layer, can the network learn this training data? Describe the results as $N$ increases. How many neurons bring complete separation of the spirals with two hidden layers?

I found that $4+4+2$ and $4+4+4$ neurons give very unstable iterations for that spiral graph. There were spikes in the training loss until the algorithm stopped trying. playground.tensorflow.org was a gift to the world from Daniel Smilkov.

# Python and Julia Codes: Recognizing Handwritten Digits

The codes on this book’s website are a gift from Ruochen Li, who took the Learning from Data course 18.065 in 2022. I am very grateful! Image recognition is an excellent example based on measuring the grayscale of each pixel in the training set taken from MNIST (a typical size is 60,000 images). The problem is made more difficult by irregular handwriting and uncentered placement.

You can experiment with different sizes of the training set. Try activation functions like tanh in addition to ReLU. The batch size and the number of cycles (epochs) and the learning rate (stepsize) determine the training accuracy and speed. An appropriate loss function to minimize is categorical_crossentropy, when there are 10 categories 0 to 9 for the output number. And “softmax” is the final step when converting 10 numbers $w_{0}$ to $w_{9}$ into 10 probabilities $p_{0}$ to $p_{9}$ that add to 1 :

Softmax Probabilities $p_{j}=\frac{1}{S}e^{w_j}$ where $S=\sum_{k=0}^{9}e^{w_k}$

I hope your experiments are successful. Please see math.mit.edu/linearalgebra and https://www.simplilearn.com/keras-vs-tensorflow-vs-pytorch-article.

<!-- page 397 -->

# 10.3 Mean, Variance, and Covariance

1 The probabilities $p_{1}$ to $p_{n}$ of outcomes $x_{1}$ to $x_{n}$ are positive numbers adding to 1.
2 The mean $m$ is the average value or expected value of the outcome: $m=\sum p_{i}x_{i}$.
3 The variance $\sigma^{2}$ is the average squared distance from the mean $\sum p_{i}(x_{i}-m)^{2}$.
4 The covariance of random $x_{i},y_{j}$ with means $m_{x},m_{y}$ is $\sum\sum p_{ij}(x_{i}-m_{x})(y_{j}-m_{y})$.

The mean is simple and we will start there. Right away we have two different situations. We may have the results (sample values) from a completed trial, or we may have the expected results (expected values) from future trials. Examples will show the difference:

Sample values Five random freshmen have ages 18, 17, 18, 19, 17

Sample mean $\frac{1}{5}(18+17+18+19+17)=17.8$ based on the data

Probabilities The ages in a freshmen class are 17 (20%), 18 (50%), or 19 (30%)

Expected age $E[x]$ of a random freshman $=(0.2)17+(0.5)18+(0.3)19=18.1$

Both numbers 17.8 and 18.1 are correct averages. The sample mean starts with $N$ samples $x_{1}$ to $x_{N}$ from a completed trial. Their mean is the average of the $N$ observed samples :

$$
\text{Sample mean}\quad m=\mu=\frac{1}{N}(x_{1}+x_{2}+\cdots+x_{N})\tag{1}
$$

The expected value of $x$ starts with the probabilities $p_{1},\ldots,p_{n}$ of the ages $x_{1},\ldots,x_{n}$:

$$
\text{Expected value}\quad m=E[x]=p_{1}x_{1}+p_{2}x_{2}+\cdots+p_{n}x_{n}\tag{2}
$$

This is $p\cdot x$. The number $\mathrm{E}[x]$ tells us what to expect, $m=\mu$ tells us what we got.

A fair coin has probability $p_{0}=\frac{1}{2}$ of tails and $p_{1}=\frac{1}{2}$ of heads. Then $\mathbf{E}[\boldsymbol{x}]=\frac{1}{2}(0)+\frac{1}{2}(1)$. The fraction of heads in $N$ coin flips is the sample mean. The “Law of Large Numbers” says that with probability 1, the sample mean will converge to its expected value $\mathbf{E}[\boldsymbol{x}]=\frac{1}{2}$ as the sample size $N$ increases. This does not mean that if we have seen more tails than heads, the next sample is likely to be heads. The odds remain 50-50.

The first 1000 flips do affect the sample mean. But 1000 flips will not affect its limit—because you are dividing by $N\to\infty$.

Note Probability and statistics are essential for modern applied mathematics. With multiple experiments, the mean $m$ is a vector. The variances/covariances go into a matrix. Then linear algebra diagonalizes that covariance matrix and we can understand it.

<!-- page 398 -->

# Variance (around the mean)

The variance $\sigma^{2}$ measures expected distance (squared) from the expected mean $E[x]$. The sample variance $S^{2}$ measures actual distance (squared) from the actual sample mean. The square root is the standard deviation $\sigma$ or $S$. After an exam, I email the results $\mu$ and $S$ to the class. I don't know the expected $m$ and $\sigma^{2}$ because I don't know the probabilities $p_{0}$ to $p_{100}$ for each score. (After 60 years, I still have no idea what to expect.)

The distance is always from the mean—sample or expected. We are looking for the size of the “spread” around the mean value $x=m$. Start with $N$ samples.

$$
\text{Sample variance}\qquad S^{2}=\frac{1}{N-1}\left[(x_{1}-m)^{2}+\cdots+(x_{N}-m)^{2}\right]\tag{3}
$$

The sample ages $x=18,17,18,19,17$ have mean $m=17.8$. That sample has variance 0.7:

$$
S^{2}=\frac{1}{4}\left[(.2)^{2}+(-.8)^{2}+(.2)^{2}+(1.2)^{2}+(-.8)^{2}\right]=\frac{1}{4}(2.8)=0.7
$$

The minus signs disappear when we compute squares. Please notice ! Statisticians divide by $N-1=4$ (and not $N=5$) so that $S^{2}$ is an unbiased estimate of $\sigma^{2}$. One degree of freedom is already accounted for in the sample mean.

An important identity comes from splitting each $(x-m)^{2}$ into $x^{2}-2mx+m^{2}$:

$$
\text{sum of }(x_{i}-m)^{2}=(\text{sum of }x_{i}^{2})-2m(\text{sum of }x_{i})+(\text{sum of }m^{2})
$$

$$
\text{sum of }(x_{i}-m)^{2}=(\text{sum of }x_{i}^{2})-Nm^{2}.\tag{4}
$$

This is an equivalent way to find $(x_{1}-m)^{2}+\cdots+(x_{N}-m^{2})$ by adding $x_{1}^{2}+\cdots+x_{N}^{2}$.

Now start with probabilities $p_{i}$ (never negative!) instead of samples. We find expected values instead of sample values. The variance $\sigma^{2}$ is the crucial number in statistics.

$$
\textbf{Variance}\quad\sigma^{2}=\textbf{E}\left[(x-m)^{2}\right]=p_{1}(x_{1}-m)^{2}+\cdots+p_{n}(x_{n}-m)^{2}.\tag{5}
$$

We are squaring the distance from the expected value $m=E[x]$. We don't have samples, only expectations. We know probabilities but we don't know the experimental outcomes. Equation (3) for the sample variance $S^{2}$ extends directly to equation (6) for the variance $\sigma^{2}$:

$$
\text{Sum of }p_{i}(x_{i}-m)^{2}=(\text{Sum of }p_{i}x_{i}^{2})-(\text{Sum of }p_{i}x_{i})^{2}\text{ or }\boxed{\boldsymbol{\sigma}^{2}=\text{E}[\boldsymbol{x}^{2}]-(\text{E}[\boldsymbol{x}])^{2}}\tag{6}
$$

Example 1 Coin flipping has outputs $x=0$ and 1 with probabilities $p_{0}=p_{1}=\frac{1}{2}$.

Mean m $=\frac{1}{2}(0)+\frac{1}{2}(1)=\frac{1}{2}=$ average outcome = E[x]

Variance $\sigma^{2}=\frac{1}{2}\left(0-\frac{1}{2}\right)^{2}+\frac{1}{2}\left(1-\frac{1}{2}\right)^{2}=\frac{1}{8}+\frac{1}{8}=\frac{1}{4}=$ average of $(\text{distance from }m)^{2}$

For the average distance (not squared) from $m$, what do we expect? $\mathbf{E}[x-m]$ is zero!

<!-- page 399 -->

Example 2 Find the variance $\sigma^{2}$ of the ages of college freshmen.

Solution The probabilities of ages $x_{i}=17,18,19$ were $p_{i}=0.2$ and 0.5 and 0.3. The expected value was $m=\sum p_{i}x_{i}=18$.1. The variance uses those same probabilities:

$$
\begin{aligned}\sigma^{2}&=(0.2)(17-18.1)^{2}+(0.5)(18-18.1)^{2}+(0.3)(19-18.1)^{2}\\&=(0.2)(1.21)+(0.5)(0.01)+(0.3)(0.81)=0.49. Then\sigma=0.7.\end{aligned}
$$

This measures the spread of 17, 18, 19 around $E[x]$, weighted by probabilities 0.2, 0.5, 0.3.

# Continuous Probability Distributions

Up to now we have allowed for ages 17, 18, 19: 3 outcomes. If we measure age in days instead of years, there will be too many possible ages. Better to allow every number between 17 and 20—a continuum of possible ages. Then probabilities $p_{1},p_{2},p_{3}$ for ages $x_{1}$, $x_{2}$, $x_{3}$ change to a probability distribution $p(x)$ for a range of ages $17\leq x\leq20$.

The best way to explain probability distributions is to give you two examples. They will be the uniform distribution and the normal distribution. The first (uniform) is easy. The normal distribution is all-important.

Uniform distribution Suppose ages are uniformly distributed between 17.0 and 20.0. All those ages are “equally likely”. Of course any one exact age has no chance at all. There is zero probability that you will hit the exact number $x=17.1$ or $x=17+\sqrt{2}$. But you can provide the chance $F(x)$ that a random freshman has age less than $x$:

The chance of age less than $x$ is $F(x)=\frac{1}{3}(x-17)$

17 to 20 : $F$ goes from 0 to 1

From 17 to 20, the cumulative distribution $F(x)$ increases linearly because $p$ is constant.

You could say that $p(x)\,dx$ is the probability of a sample falling in between $x$ and $x+dx$. This is “infinitesimally true”: $p(x)\,dx$ is $F(x+dx)-F(x)$. Here is calculus:

$p(x)$ is the derivative of $F(x)$ and $F(x)$ is the integral of $p(x)$.

$$
\textbf{Probability of }a\leq x\leq b=\int_{a}^{b}p(x)dx=F(b)-F(a)\tag{7}
$$

$F(b)$ is the probability of $x\leq b$. Subtract $F(a)$ to keep $x\geq a$. That leaves Prob $\{a\leq x\leq b\}$.

<!-- page 400 -->

Mean and Variance of $p(x)$

![](../images/c74f154abb2ed173239e7a73.png)

![](../images/63091c10f90a60685343ccf0.png)

*Figure 10.6: $F(x)$ is the cumulative distribution and its derivative $p(x)=dF/dx$ is the probability density function (pdf). The area up to $x$ under the graph of $p(x)$ is $F(x)$.*

What are the mean $m$ and variance $\sigma^{2}$ for a probability distribution? Previously we added $p_{i}x_{i}$ to get the mean (expected value). With a continuous distribution we integrate $xp(x)$:

$$
\begin{array}{ll}\mathbf{Mean}&m=\mathbf{E}[x]=\int x\,p(x)\,dx\\\mathbf{Variance}&\sigma^{2}=\mathbf{E}\left[(x-m)^{2}\right]=\int p(x)\,(x-m)^{2}\,dx\end{array}
$$

When ages are uniform between 17 and 20, the mean is $m=18.5$ with variance $\sigma^{2}=\frac{3}{4}$.

$$
\sigma^{2}=\int_{17}^{20}\frac{1}{3}(x-18.5)^{2}dx=\int_{0}^{3}\frac{1}{3}(x-1.5)^{2}dx=\frac{1}{9}(x-1.5)^{3}\Bigg]_{x=0}^{x=3}=\frac{2}{9}(1.5)^{3}=\frac{3}{4}.
$$

That is a typical example, and here is the complete picture for a uniform $p(x)$, $0$ to $a$.

$$
\begin{cases}\textbf{Uniform for }0\leq x\leq a&\textbf{Density }p(x)=\frac{1}{a}\quad\textbf{Cumulative }F(x)=\frac{x}{a}\\\textbf{Mean }m=\int x\ p(x)\,dx=\frac{a}{2}&\textbf{Variance }\sigma^{2}=\int_{0}^{a}\frac{1}{a}\left(x-\frac{a}{2}\right)^{2}\,dx=\frac{a^{2}}{12}\end{cases}
$$

For one random number between 0 and 1 (mean $\frac{1}{2}$) the variance is $\sigma^{2}=\frac{1}{12}$.

# Normal Distribution : Bell-shaped Curve

The normal distribution is also called the “Gaussian” distribution. It is the most important of all probability density functions $p(x)$. The reason for its overwhelming importance comes from repeating an experiment and averaging the outcomes. Each experiment has its own distribution (like heads and tails). The average approaches a normal distribution.

<!-- page 401 -->

Central Limit Theorem (informal) The average of $N$ samples of “any” probability distribution approaches a normal distribution as $N\to\infty$.

![](../images/c28907ea5e73dc680f726587.png)

*Figure 10.7: The standard normal distribution $p(x)$ has mean $m=0$ and $\sigma=1$.*

The “standard normal distribution” $p(x)$ is symmetric around x = 0, so its mean value is m = 0. It is chosen to have a standard variance $\sigma^{2}=1$. It is called $\mathbf{N}(0,1)$.

The graph of $p(x)=\frac{1}{\sqrt{2\pi}}e^{-x^2/2}$ is the bell-shaped curve with variance $\sigma^{2}=1$.

The integral to compute $\sigma^{2}$ uses the idea in Problem 11 to reach 1. Figure 10.7 shows a graph of $p(x)$ for $\mathbf{N}(0,\sigma^{2})$ and also its cumulative distribution $F(x)=$ integral of $p(x)$. From $F(x)=$ area under $p(x)$ you see a very important approximation for opinion polling : The probability that a random sample falls between $-\sigma$ and $\sigma$ is $F(\sigma)-F(-\sigma)\approx\frac{2}{3}$.

Similarly, the probability that a random $x$ lies between $-2\sigma$ and $2\sigma$ (“less than two standard deviations from the mean”) is $F(2\sigma)-F(-2\sigma)\approx0.95$. If you have an experimental result further than $2\sigma$ from the mean, it is fairly sure to be not accidental. The normal distribution with any mean $m$ and standard deviation $\sigma$ comes by shifting and stretching $e^{-x^2/2}/\sqrt{2\pi}$. Shift $x$ to $x-m$. Stretch $x-m$ to $(x-m)/\sigma$.

Gaussian density $p(x)$ $p(x)=\frac{1}{\sigma\sqrt{2\pi}}e^{-(x-m)^{2}/2\sigma^{2}}$ (8) Normal distribution $\mathbf{N}(m,\sigma^{2})$

The integral of $p(x)$ is $F(x)$—the probability that a random sample will fall below $x$. There is no simple formula to integrate $e^{-x^2/2}$, so $F(x)$ is computed very carefully.

<!-- page 402 -->

# Mean and Variance: $N$ Coin Flips and $N\to\infty$

The mean value is $m=\frac{1}{2}(1)+\frac{1}{2}(-1)=0$. The variance is $\sigma^{2}=\frac{1}{2}(1)^{2}+\frac{1}{2}(-1)^{2}=1$. The key question is the average $A_{N}=(x_{1}+\cdots+x_{N})/N$. The independent $x_{i}$ are $\pm1$ and we are dividing their sum by $N$. The expected mean of $A_{N}$ is still zero. The law of large numbers says that this sample average $A_{N}=($\#heads-$\#tails)/N$ approaches zero with probability 1. How fast does $A_{N}$ approach zero? What is its variance $\sigma_{N}^{2}$?

By linearity $\sigma_{N}^{2}=\frac{\sigma^{2}}{N^{2}}+\frac{\sigma^{2}}{N^{2}}+\cdots+\frac{\sigma^{2}}{N^{2}}=N\frac{\sigma^{2}}{N^{2}}=\frac{1}{N}$ since $\sigma^{2}=1$.

Here are the results from three numerical tests: random 0 or 1 averaged over $N$ trials.
[48 1's from $N=100$] [5035 1's from $N=10000$] [19967 1's from $N=40000$].
The standardized $X=(x-m)/\sigma=\left(A_{N}-\frac{1}{2}\right)\times2\sqrt{N}$ was [-.40] [.70] [-.33].

The Central Limit Theorem says that the average of many coin flips will approach a normal distribution. Let us begin to see how that happens: binomial approaches normal. The “binomial” probabilities $p_{0},\ldots,p_{N}$ count the number of heads in $N$ coin flips.

For each (fair) flip, the probability of heads is $\frac{1}{2}$. For N = 3 flips, the probability of heads all three times is $\left(\frac{1}{2}\right)^{3}=\frac{1}{8}$. The probability of heads twice and tails once is $\frac{3}{8}$, from three sequences HHT and HTH and THH. These numbers $\frac{1}{8}$ and $\frac{3}{8}$ are pieces of $\left(\frac{1}{2}+\frac{1}{2}\right)^{3}=\frac{1}{8}+\frac{3}{8}+\frac{3}{8}+\frac{1}{8}=1$. The average number of heads in 3 flips is 1.5.

Mean $m=(3\text{ heads})\frac{1}{8}+(2\text{ heads})\frac{3}{8}+(1\text{ head})\frac{3}{8}+0=\frac{3}{8}+\frac{6}{8}+\frac{3}{8}=1.5\text{ heads}$
With $N$ flips, Example 3 (or common sense) gives a mean of $m=\Sigma x_{i}p_{i}=\frac{N}{2}$ heads.
The variance $\sigma^{2}$ is based on the squared distance from this mean $N/2$. With $N=3$ the variance is $\sigma^{2}=\frac{3}{4}$ (which is $N/4$). To find $\sigma^{2}$ we add $(x_{i}-m)^{2}p_{i}$ with $m=1.5$:

$$
\boldsymbol{\sigma^{2}}=(3-1.5)^{2}\frac{1}{8}+(2-1.5)^{2}\frac{3}{8}+(1-1.5)^{2}\frac{3}{8}+(0-1.5)^{2}\frac{1}{8}=\frac{9+3+3+9}{32}=\frac{3}{4}.
$$

For any $N$, the variance for a binomial distribution is $\sigma_{N}^{2}=N/4$. Then $\sigma_{N}=\sqrt{N}/2$.

Figure 10.8 will show how the probabilities of 0, 1, 2, 3, 4 heads in $N=4$ flips come close to a bell-shaped Gaussian. We are seeing the Central Limit Theorem in action. That Gaussian is centered at the mean value $m=N/2=2$.

<!-- page 403 -->

To reach the standard Gaussian (mean 0 and variance 1) we shift and rescale. If $x$ is the number of heads in $N$ flips—the average of $N$ zero-one outcomes—then $x$ is shifted by its mean $m=N/2$ and rescaled by $\sigma=\sqrt{N}/2$ to produce the standard $X$:

Shifted and scaled $X=\frac{x-m}{\sigma}=\frac{x-\frac{1}{2}N}{\sqrt{N}/2}$ ($N=4$ has $X=x-2$)
Subtracting $m$ is “centering” or “detrending”. The mean of $X$ is zero.
Dividing by $\sigma$ is “normalizing” or “standardizing”. The variance of $X$ is 1.

It is fun to see the Central Limit Theorem giving the right answer at the center point X = 0. At that point, the factor $e^{-X^2/2}$ equals 1. We know that the variance for N coin flips is $\sigma^{2}=N/4$. The center of the bell-shaped curve has height $1/\sqrt{2\pi}$ $\sigma=\sqrt{2/\pi N}$. What is the height at the center of the coin-flip distribution (binomial distribution)? For N = 4, the probabilities $p_{0}$ to $p_{4}$ for 0, 1, 2, 3, 4 heads come from $\left(\frac{1}{2}+\frac{1}{2}\right)^{4}$.

$$
\text{Center probability}=\frac{6}{16}\quad\left(\frac{1}{2}+\frac{1}{2}\right)^{4}=\frac{1}{16}+\frac{4}{16}+\frac{6}{16}+\frac{4}{16}+\frac{1}{16}=1.\tag{9}
$$

![](../images/fd5a7385d5a35289a10facf7.png)

*Figure 10.8: The probabilities $p=(1,4,6,4,1)/16$ for the number of heads in 4 flips. These $p_{i}$ approach a Gaussian distribution with variance $\sigma^{2}=N/4$ centered at $m=N/2$. For $X$, the Central Limit Theorem gives convergence to the normal distribution $N(0,1)$.*

The binomial $\left(\frac{1}{2}+\frac{1}{2}\right)^{N}$ tells us the probabilities for $0,1,\ldots,N$ heads
The center term is the probability of $\frac{N}{2}$ heads, $\frac{N}{2}$ tails $\frac{1}{2^{N}}\frac{N!}{(N/2)!(N/2)!}$

For $N=4$, those factorials produce $4!/2!2!=24/4=6$. For large $N$, Stirling's formula $\sqrt{2\pi N}(N/e)^{N}$ is a close approximation to $N!$. Use this formula for $N$ and twice for $N/2$:

Limit of binomial Center probability $p_{N/2}\approx\frac{1}{2^{N}}\frac{\sqrt{2\pi N}(N/e)^{N}}{\pi N(N/2e)^{N}}=\frac{\sqrt{2}}{\sqrt{\pi N}}=\frac{1}{\sqrt{2\pi}\sigma}.$ (10)

The last step used the variance $\sigma^{2}=N/4$ for $N$ coin-flips. The result $1/\sqrt{2\pi}\sigma$ matches the center value ($\sqrt{2/N\pi}$ above) for the Gaussian. The Central Limit Theorem is true :

The centered binomial distribution approaches the normal distribution $N(0,\sigma^{2})$.

<!-- page 404 -->

# Covariance Matrices and Joint Probabilities

Linear algebra enters when we run $M$ different experiments at once. We might measure age and height ($M=2$ measurements of $N$ children). Each experiment has its own mean value. So we have a vector $m=(m_{a},m_{h})$ containing two mean values. Those could be sample means of age and height. Or $m_{1}$ and $m_{2}$ could be expected values of age and height based on known probabilities.

A matrix becomes involved when we look at variances in age and in height. Each experiment will have a sample variance $S_{i}^{2}$ and an expected $\sigma_{i}^{2}=\mathrm{E}\left[(x_{i}-m_{i})^{2}\right]$ based on the squared distance from its mean. Those variances $\sigma_{1}^{2}$ and $\sigma_{2}^{2}$ will go on the main diagonal of the “variance-covariance matrix”. So far we have made no connection between the two parallel experiments. They measure different random variables, but age and height are not independent!

If we measure age and height for children, the results will be strongly correlated. Older children are generally taller. Suppose the means $m_{a}$ and $m_{h}$ are known. Then $\sigma_{a}^{2}$ and $\sigma_{h}^{2}$ are the separate variances in age and height. The new number is the covariance $\sigma_{ah}$, which measures the connection of each possible age to each possible height.

$$
\text{Covariance}\quad\sigma_{ah}=\text{E}[(\text{age}-\text{mean age})\ (\text{height}-\text{mean height})].\tag{11}
$$

This definition needs a close look. To compute $\sigma_{ah}$, it is not enough to know the probability of each age and the probability of each height. We have to know the joint probability $p_{ah}$ of each pair (age and height). This is because age is related to height. $p_{ah}=$ probability that a random child has age = $a$ and height = $h$: both at once $p_{ij}=$ probability that experiment 1 produces $x_{i}$ and experiment 2 produces $y_{j}$
Suppose experiment 1 (age) has mean $m_{1}$. Experiment 2 (height) has its own mean $m_{2}$. The covariance between experiments 1 and 2 looks at all pairs of ages $x_{i}$ and heights $y_{j}$. To match equation (11), we multiply by the joint probability $p_{ij}$ of that age-height pair.

$$
\begin{array}{r}{\text{Expected value of}}\\ {(x-m_{1})(y-m_{2})}\end{array}\boxed{\text{Covariance}}\quad\sigma_{12}=\sum_{\text{all }i,j}p_{ij}(x_{i}-m_{1})(y_{j}-m_{2})\tag{12}
$$

To capture this idea of “joint probability $p_{ij}$” we begin with two small examples.

Example 4 Flip two coins separately. With 1 for heads and 0 for tails, the results can be (1,1) or (1,0) or (0,1) or (0,0). Those four outcomes all have probability $\left(\frac{1}{2}\right)^{2}=\frac{1}{4}$. For independent experiments we multiply probabilities: The covariance will be zero.

$$
p_{ij}=\text{Probability of }(i,j)=(\text{Probability of }i)\text{ times }(\text{Probability of }j).
$$

<!-- page 405 -->

Example 5 Glue the coins together, facing the same way. The only possibilities are $(1,1)$ and $(0,0)$. Those have probabilities $\frac{1}{2}$ and $\frac{1}{2}$. The probabilities $p_{10}$ and $p_{01}$ are zero. $(1,0)$ and $(0,1)$ won't happen because the coins stick together: both heads or both tails.

Joint probability matrices

$p_{ij}$ for Examples 4 and 5

$P_{4}=\left[\begin{array}{cc}\frac{1}{4}&\frac{1}{4}\\\frac{1}{4}&\frac{1}{4}\end{array}\right]\quad\text{and}\quad P_{5}=\left[\begin{array}{cc}\frac{1}{2}&0\\0&\frac{1}{2}\end{array}\right].$

Let me stay longer with $P$, to show it in good matrix notation. The matrix shows the probability $p_{ij}$ of each pair $(x_{i},y_{j})$—starting with $(x_{1},y_{1})=(\text{heads},\text{heads})$ and $(x_{1},y_{2})=(\text{heads},\text{tails})$. Notice the row sums $p_{1},p_{2}$ and column sums $P_{1},P_{2}$ and the total sum $=1$.

Probability matrix $P=\begin{bmatrix}p_{11}&p_{12}\\p_{21}&p_{22}\end{bmatrix}$ $p_{11}+p_{12}=p_{1}$ $\begin{pmatrix}\text{first}\\\text{coin}\end{pmatrix}$

(second coin) column sums $P_{1}$ $P_{2}$ 4 entries add to 1

Those sums $p_{1},p_{2}$ and $P_{1},P_{2}$ are the marginals of the joint probability matrix $P$:

$p_{1}=p_{11}+p_{12}=\text{chance of heads from coin 1 (coin 2 can be heads or tails)}$

$P_{1}=p_{11}+p_{21}=\text{chance of heads from coin 2 (coin 1 can be heads or tails)}$

Example 4 showed independent random variables. Every probability $p_{ij}$ equals $p_{i}$ times $p_{j}$ ($\frac{1}{2}$ times $\frac{1}{2}$ gave $p_{ij}=\frac{1}{4}$ in that example). In this case the covariance $\sigma_{12}$ will be zero. Heads or tails from the first coin gave no information about the second coin.

Zero covariance $\sigma_{12}$ for independent trials

$V=\begin{bmatrix}\sigma_{1}^{2}&0\\0&\sigma_{2}^{2}\end{bmatrix}=\text{diagonal covariance matrix }V.$

Independent experiments have $\sigma_{12}=0$ because every $p_{ij}$ equals $(p_{i})(p_{j})$ in equation (12).

$$
\sigma_{12}=\sum_{i}\sum_{j}(p_{i})(p_{j})(x_{i}-m_{1})(y_{j}-m_{2})=\left[\sum_{i}(p_{i})(x_{i}-m_{1})\right]\left[\sum_{j}(p_{j})(y_{j}-m_{2})\right]=[0][0].
$$

Example 6 The glued coins show perfect correlation. Heads on one means heads on the other. The covariance $\sigma_{12}$ moves from 0 to $\sigma_{1}$ times $\sigma_{2}$. This is the largest possible value of $\sigma_{12}$. Here it is $\left(\frac{1}{2}\right)\left(\frac{1}{2}\right)=\sigma_{12}=\left(\frac{1}{4}\right)$, as a separate computation confirms:

$$
\mathbf{Means}=\frac{1}{2}\quad\sigma_{12}=\frac{1}{2}\left(1-\frac{1}{2}\right)\left(1-\frac{1}{2}\right)+0+0+\frac{1}{2}\left(0-\frac{1}{2}\right)\left(0-\frac{1}{2}\right)=\frac{1}{4}
$$

Heads or tails from coin 1 gives complete information about heads or tails from coin 2:

Glued coins give largest possible covariances Singular covariance matrix: determinant = 0

$$
V_{\text{glue}}=\left[\begin{array}{cc}\sigma_{1}^{2}&\sigma_{1}\sigma_{2}\\\sigma_{1}\sigma_{2}&\sigma_{2}^{2}\end{array}\right]
$$

<!-- page 406 -->

Always $\sigma_{1}^{2}\sigma_{2}^{2}\geq(\sigma_{12})^{2}$. Thus $\sigma_{12}$ is between $-\sigma_{1}\sigma_{2}$ and $\sigma_{1}\sigma_{2}$. The matrix $V$ is positive definite (or in this singular case of glued coins, $V$ is positive semidefinite). Those are important facts about all $M$ by $M$ covariance matrices $V$ for $M$ experiments.

Note that the sample covariance matrix $S$ from $N$ trials is certainly semidefinite. Every sample $X=(age,height)$ contributes to the sample mean $\overline{X}=(m_{a},m_{h})$. Each rank-one term $(X_{i}-\overline{X})(X_{i}-\overline{X})^{T}$ is positive semidefinite and we just add to reach the sample matrix $S$. No probabilities in $S$, use the actual outcomes:

$$
\overline{\boldsymbol{X}}=\frac{X_{1}+\cdots+X_{N}}{N}\quad\boldsymbol{S}=\frac{(X_{1}-\overline{X})(X_{1}-\overline{X})^{\mathrm{T}}+\cdots+(X_{N}-\overline{X})(X_{N}-\overline{X})^{\mathrm{T}}}{N-1}\tag{13}
$$

# The Covariance Matrix V is Positive Semidefinite

Come back to the expected covariance $\sigma_{12}$ between two experiments 1 and 2 (two coins):

$$
\begin{array}{r}{\sigma_{12}=\operatorname*{expected\ value\ of}\operatorname{[}(output\ 1-mean\ 1)\ \operatorname{times}\ (output\ 2-mean\ 2)]}\\\sigma_{12}=\sum\sum p_{ij}(x_{i}-m_{1})(y_{j}-m_{2}).\ \operatorname{The\ sum\ includes\ all\ pairs\ i,j.}\end{array}\tag{14}
$$

$p_{ij}\geq0$ is the probability of seeing output $x_{i}$ in experiment 1 and $y_{j}$ in experiment 2. Some pair of outputs must appear. Therefore the $n^{2}$ joint probabilities $p_{ij}$ add to 1.

$$
\text{Total probability (all pairs) is 1}\qquad\sum_{\text{all}}\sum_{i,j}p_{ij}=1.\tag{15}
$$

Here is another fact we need. Fix on one particular output $x_{i}$ in experiment 1. Allow all outputs $y_{j}$ in experiment 2. Add the probabilities of $(x_{i},y_{1}),(x_{i},y_{2}),\ldots,(x_{i},y_{n})$:

Row sum $p_{i}$ of $P$ $\sum_{j=1}^{n}p_{ij}=$ probability $p_{i}$ of $x_{i}$ in experiment 1. (16)

(16)

Some $y_{j}$ must happen in experiment 2 ! Whether the two coins are completely separate or glued, we get the same answer $\frac{1}{2}$ for the probability $p_{H}=p_{HH}+p_{HT}$ that coin 1 is heads:

$$
(separate)P_{HH}+P_{HT}=\frac{1}{4}+\frac{1}{4}=\frac{1}{2}\quad(glued)P_{HH}+P_{HT}=\frac{1}{2}+0=\frac{1}{2}.
$$

That basic reasoning allows us to write one matrix formula that includes the covariance $\sigma_{12}$ along with the separate variances $\sigma_{1}^{2}$ and $\sigma_{2}^{2}$ for experiment 1 and experiment 2. We get the whole covariance matrix $V$ by adding the matrices $V_{ij}$ for each pair $(i,j)$:

$$
\begin{vmatrix}\text{Covariance matrix }V=\text{sum of all }V_{ij}&V=\sum\limits_{\text{all}}\sum\limits_{i,j}p_{ij}\begin{bmatrix}(x_{i}-m_{1})^{2}&(x_{i}-m_{1})(y_{j}-m_{2})\\ (x_{i}-m_{1})(y_{j}-m_{2})&(y_{j}-m_{2})^{2}\end{bmatrix}\end{vmatrix}\tag{17}
$$

<!-- page 407 -->

Off the diagonal, this is equation (12) for the covariance $\sigma_{12}$. On the diagonal, we are getting the ordinary variances $\sigma_{1}^{2}$ and $\sigma_{2}^{2}$. I will show in detail how we get $V_{11}=\sigma_{1}^{2}$ by using equation (16). Allowing all $j$ just leaves the probability $p_{i}$ of $x_{i}$ in experiment 1:

$$
V_{11}=\sum_{\text{all}}\sum_{i,j}p_{ij}(x_{i}-m_{1})^{2}=\sum_{\text{all}}i\quad(\text{probability of }x_{i})(x_{i}-m_{1})^{2}=\sigma_{1}^{2}.\tag{18}
$$

Please look at that twice. It is the key to producing the whole covariance matrix by one formula (17). The beauty of that formula is that it combines 2 by 2 matrices $V_{ij}$. And the matrix $V_{ij}$ in (17) for each pair of outcomes $i,j$ is positive semidefinite:

$V_{ij}$ has diagonal entries $p_{ij}(x_{i}-m_{1})^{2}\geq0$ and $p_{ij}(y_{j}-m_{2})^{2}\geq0$ and $\det(V_{ij})=0$. That matrix $V_{ij}$ has rank 1. Equation (17) multiplies $p_{ij}$ times column $U$ times row $U^{\mathrm{T}}$:

$$
\begin{bmatrix}(x_{i}-m_{1})^{2}&(x_{i}-m_{1})(y_{j}-m_{2})\\ (x_{i}-m_{1})(y_{j}-m_{2})&(y_{j}-m_{2})^{2}\end{bmatrix}=\begin{bmatrix}x_{i}-m_{1}\\y_{j}-m_{2}\end{bmatrix}\begin{bmatrix}x_{i}-m_{1}&y_{j}-m_{2}\end{bmatrix}(19)
$$

Every matrix $p_{ij}UU^{T}$ is positive semidefinite. So the whole matrix $V$ (the sum of those rank 1 matrices) is at least semidefinite—and usually $V$ is positive definite :

The covariance matrix $V$ is positive definite unless the experiments are dependent.

Now we move from two variables $x$ and $y$ to $M$ variables like age-height-weight. Each child has an age-height-weight vector $X$ with $M=3$ components. The covariance matrix $V$ is now $M$ by $M$. The matrix $V$ is created from the output vectors $X$ and their average $\overline{X}=E[X]$:

$$
$\text{Covariance matrix}$ $V=E\left[\left(X-\overline{X}\right)\left(X-\overline{X}\right)^{\mathrm{T}}\right]$ $V_{ij}=p_{ij}\left(X_{i}-m_{i}\right)\left(X_{j}-m_{j}\right)$ (20)
$$

Remember that $XX^{T}$ and $\overline{X}\overline{X}^{T}=(column)(row)$ are $M$ by $M$ matrices.

For $M=1$ (one variable) you see that $\overline{X}$ is the mean $m$ and $V$ is the variance $\sigma^{2}$. For $M=2$ (two coins) you see that $\overline{X}$ is $(m_{1},m_{2})$ and $V$ matches equation (17). The expectation always adds up outputs times their probabilities. For age-height-weight the output could be $X=(5$ years, 31 inches, 48 pounds) and its probability is p5,31,48.

[^15]: Now comes a new idea. Take any linear combination $c^{\mathrm{T}}X=c_{1}X_{1}+\cdots+c_{M}X_{M}$. With $c=(6,2,5)$ this would be $c^{\mathrm{T}}X=6\times\mathrm{age}+2\times\mathrm{height}+5\times\mathrm{weight}$. By linearity we know that mean of $c^{\mathrm{T}}X$ = expected value $\mathrm{E}\left[c^{\mathrm{T}}X\right]=c^{\mathrm{T}}\mathrm{E}\left[X\right]=c^{\mathrm{T}}\overline{X}$ :
$\mathrm{E}\left[c^{\mathrm{T}}X\right]=c^{\mathrm{T}}\mathrm{E}\left[X\right]=6$ (expected age) + 2 (expected height) + 5 (expected weight).

<!-- page 408 -->

More than the mean of $c^{\mathrm{T}}X$, we also know its variance $\sigma^{2}=c^{\mathrm{T}}Vc$:

$$
\text{Variance of }\boldsymbol{c}^{\text{T}}\boldsymbol{X}=\boldsymbol{c}^{\text{T}}\boldsymbol{\mathbf{E}}\left[\left(\boldsymbol{X}-\overline{\boldsymbol{X}}\right)\left(\boldsymbol{X}-\overline{\boldsymbol{X}}\right)^{\text{T}}\right]\boldsymbol{c}=\boldsymbol{c}^{\text{T}}\boldsymbol{V}\boldsymbol{c}\tag{21}
$$

Now the key point: The variance of $c^{\mathrm{T}}X$ can never be negative. So $c^{\mathrm{T}}Vc\geq0$. New proof: The covariance matrix $V$ is positive semidefinite by the energy test $c^{\mathrm{T}}Vc\geq0$.
Covariance matrices $V$ open up the link between probability and linear algebra: $V$ equals $Q\Lambda Q^{\mathrm{T}}$ with eigenvalues $\lambda_{i}\geq0$ and orthonormal eigenvectors $q_{1}$ to $q_{M}$.

Diagonalizing the covariance matrix $V$ means finding $M$ independent experiments as combinations of the original $M$ experiments.

# The Covariance Matrix for $Z=AX$

Here is a good way to see $\sigma_{\boldsymbol{z}}^{2}$ when $z=x+y$. Think of $(x,y)$ as a column vector $\boldsymbol{X}$. Think of the 1 by 2 matrix $\boldsymbol{A}=\begin{bmatrix}1&1\end{bmatrix}$ multiplying that column vector $\boldsymbol{X}=(x,y)$. Then $\boldsymbol{A}\boldsymbol{X}$ is the sum $z=x+y$. The variance $\sigma_{\boldsymbol{z}}^{2}$ goes into matrix notation as

$$
\boldsymbol{\sigma}_{\boldsymbol{z}}^{2}=\begin{bmatrix}1&1\end{bmatrix}\begin{bmatrix}\sigma_{x}^{2}&\sigma_{xy}\\\sigma_{xy}&\sigma_{y}^{2}\end{bmatrix}\begin{bmatrix}1\\1\end{bmatrix}\quad\text{which is}\quad\boldsymbol{\sigma}_{\boldsymbol{z}}^{2}=\boldsymbol{A}\boldsymbol{V}\boldsymbol{A}^{\mathrm{T}}.\tag{22}
$$

Now for the main point. The vector $X$ could have $M$ components coming from $M$ experiments (instead of only 2). Those experiments will have an $M$ by $M$ covariance matrix $V_{X}$. The matrix $A$ could be $K$ by $M$. Then $AX$ is a vector with $K$ combinations of the $M$ outputs (instead of one combination $x+y$ of two outputs).

That vector $Z=AX$ of length $K$ has a $K$ by $K$ covariance matrix $V_{Z}$. Then the great rule for covariance matrices—of which equation (22) was only a 1 by 2 example—is this beautiful formula: The covariance matrix of $AX$ is $A$ (covariance matrix of $X$) $A^{T}$:

$$
The\ covariance\ matrix\ of\ Z=AX\quad\boxed{V_{Z}=AV_{X}A^{T}}\tag{23}
$$

To me, this neat formula shows the beauty of matrix multiplication. I won't prove this formula, just admire it. It is constantly used in applications.

# The Correlation $\rho$

Correlation $\rho_{xy}$ is closely related to covariance $\sigma_{xy}$. They both measure dependence or independence. Start by rescaling or “standardizing” the random variables $x$ and $y$ The new $X=x/\sigma_{x}$ and $Y=y/\sigma_{y}$ have variance $\sigma_{X}^{2}=\sigma_{Y}^{2}=1$. This is just like dividing a vector $v$ by its length to produce a unit vector $v/||v||$ of length 1.

The correlation of $x$ and $y$ is the covariance of $X$ and $Y$. If the original covariance of $x$ and $y$ was $\sigma_{xy}$, then rescaling to $X$ and $Y$ gives correlation $\rho_{xy}=\sigma_{xy}/\sigma_{x}\sigma_{y}$.

$$
\text{Correlation }\rho_{xy}=\frac{\sigma_{xy}}{\sigma_{x}\sigma_{y}}=\text{covariance of }\frac{x}{\sigma_{x}}\text{ and }\frac{y}{\sigma_{y}}
$$

$$
\text{Always }-1\leq\rho_{xy}\leq1
$$

<!-- page 409 -->

# Problem Set 10.3

1 If all 24 samples from a population produce the same age $x=20$, what are the sample mean $\mu$ and the sample variance $S^{2}$? What if $x=20$ or $21$, 12 times each?

2 Add 7 to every output $x$. What happens to the mean and the variance? What are the new sample mean, the new expected mean, and the new variance?

3 We know: $\frac{1}{3}$ of all integers are divisible by 3 and $\frac{1}{7}$ of integers are divisible by 7. What fraction of integers will be divisible by 3 or 7 or both?

4 Suppose you sample from the numbers 1 to 1000 with equal probabilities 1/1000. What are the probabilities $p_{0}$ to $p_{9}$ that the last digit of your sample is 0, ..., 9? What is the expected mean $m$ of that last digit? What is its variance $\sigma^{2}$?

5 Sample again from 1 to 1000 but look at the last digit of the sample squared. That square could end with $x=0,1,4,5,6$, or 9. What are the probabilities $p_{0},p_{1},p_{4},p_{5},p_{6},p_{9}$? What are the (expected) mean $m$ and variance $\sigma^{2}$ of that number $x$?

6 (a little tricky) Sample again from 1 to 1000 with equal probabilities and let $x$ be the first digit ($x=1$ if the number is 15). What are the probabilities $p_{1}$ to $p_{9}$ (adding to 1) of $x=1,\ldots,9$? What are the mean and variance of $x$?

7 Suppose you have $N=4$ samples $157,312,696,602$ in Problem 5. What are the first digits $x_{1}$ to $x_{4}$ of the squares? What is the sample mean $\mu$? What is the sample variance $S^{2}$? Remember to divide by $N-1=3$ and not $N=4$.

8 Equation (4) gave a second equivalent form for $S^{2}$ (the variance using samples):

$$
S^{2}=\frac{1}{N-1}\operatorname{sum\ of}(x_{i}-m)^{2}=\frac{1}{N-1}\left[\left(\operatorname{sum\ of}x_{i}^{2}\right)-Nm^{2}\right].
$$

Verify the matching identity for the expected variance $\sigma^{2}$ (using $m=\sum p_{i}x_{i}$):

$$
\sigma^{2}=\operatorname{sum\ of}p_{i}(x_{i}-m)^{2}=(\operatorname{sum\ of}p_{i}x_{i}^{2})-m^{2}.
$$

9 Computer experiment: Find the average $A_{1000000}$ of a million random 0-1 samples ! What is your value of the standardized variable $X=\left(A_{N}-\frac{1}{2}\right)\times2\sqrt{N}$ ?

10 For any function $f(x)$ the expected value is $E[f]=\sum p_{i}f(x_{i})$ or $\int p(x)f(x)\,dx$ (discrete or continuous probability). The function can be $x$ or $(x-m)^{2}$ or $x^{2}$. If the mean is $E[x]=m$ and the variance is $E[(x-m)^{2}]=\sigma^{2}$, what is $E[x^{2}]$?

11 Show that the standard normal distribution $p(x)$ has total probability $\int p(x)\,dx=1$ as required. A famous trick multiplies $\int p(x)\,dx$ by $\int p(y)\,dy$ and computes the integral over all $x$ and all $y$ ($-\infty$ to $\infty$). The trick is to replace $dx\,dy$ in that double integral by $r\,dr\,d\theta$ (polar coordinates with $x^{2}+y^{2}=r^{2}$). Explain each step:

$$
2\pi\int_{-\infty}^{\infty}p(x)\,dx\int_{-\infty}^{\infty}p(y)\,dy=\iint_{-\infty}^{\infty}e^{-(x^2+y^2)/2}dx\,dy=\int_{\theta=0}^{2\pi}\int_{r=0}^{\infty}e^{-r^2/2}\,r\,dr\,d\theta=2\pi.
$$

<!-- page 410 -->

# Thoughts about the success of Deep Learning

A mathematician naturally asks, “What question has deep learning answered? Is it a unique and complete answer, or will there be new ideas that replace or extend it? What is the key to its success?” I don’t have fully satisfying answers, but the questions are important.

The framework seems clear. We are given training data $v$, and we know what object $w$ it describes. We want to create a function $F$ so that $F(v)$ is close to or equal to $w$. (Close means an approximation $F(v)\approx w$. Equal means an interpolation $F(v)=w$.) The essential requirement is that $F$ generalizes successfully to new test data $V$. The assumption is that $v$ and $V$ come from populations that are statistically similar or even identical. Success is achieved if $F(V)$ is near the actual result $W$ from the test data $V$.
In brief, we look for a function that (nearly) interpolates the training data and successfully extrapolates to the test data.

The hard question is: What shall be the form of $F$? Successful generalization is asking for “stability”—if $V$ is near to $v$, then $F(V)$ is near to $F(v)$. We can also hope for simplicity—constructing $F(v)$ and evaluating $F(V)$ must not take forever.

I think it is correct to say that classical answers failed. If $F$ is a polynomial—or any linear combination of preselected functions—then good results in a high-dimensional space have been very elusive. At the other extreme is the “finite element method”—which uses low degree piecewise polynomials and more or less preselected interpolation points. That idea works well in structural engineering. It seems to be less successful for the tremendous variety of applications of deep learning—which often has no visible structure at all.

The key to success (unexpected success) could lie in composition $F_{L}(\ldots(F_{2}(F_{1}(v))))$ of simple functions. That process quickly brings an amazing complexity. The functions in this book were continuous and piecewise linear (provided ReLU is chosen).

Other authors have explored the use of rational functions (known to provide good approximation to a wide class of functions but dangerous near poles). And the crucial understanding of generalization continues to move forward.

It is truly remarkable that the composition of such simple functions has revolutionized our power of approximation and our boldness in new applications.
